// Package forms implements the /forms surface: the On-site forms a customer site shows and submits,
// authenticated by the collect key.
package forms

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/forms/formerror"
	"github.com/getsphericon/sphericon/internal/api/forms/resources"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

const (
	configCache  = "public, max-age=60, must-revalidate"
	contentCache = "public, max-age=3600, immutable"
)

var converter = &resources.ConverterImpl{}

type handlers struct {
	keys        *auth.CollectSecurityHandler
	forms       *onsiteforms.Module
	submissions *onsiteforms.Submissions
}

var _ formsapi.Handler = handlers{}

// New builds the /forms handler over the On-site forms and their submissions. No answer is cached
// unless its operation says so.
func New(keys *auth.CollectSecurityHandler, forms *onsiteforms.Module, submissions *onsiteforms.Submissions) (http.Handler, error) {
	srv, err := formsapi.NewServer(handlers{keys: keys, forms: forms, submissions: submissions},
		formsapi.WithPathPrefix(paths.Forms), formsapi.WithErrorHandler(formerror.ErrorHandler),
	)
	if err != nil {
		return nil, err
	}
	handler := problem.Middleware[formsapi.Handler](srv)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		handler.ServeHTTP(w, r)
	}), nil
}

func (h handlers) FormConfigRead(ctx context.Context, params formsapi.FormConfigReadParams) (formsapi.FormConfigReadRes, error) {
	scope, required, err := h.keys.FormWorkspace(ctx, params.Key)
	if err != nil {
		return nil, err
	}
	forms, err := h.forms.PublicList(ctx, scope)
	if err != nil {
		return nil, err
	}
	response := formsapi.FormConfig{RequireTrackerConsent: required, Forms: converter.PublishedForms(forms)}
	etag, err := etagOf(&response)
	if err != nil {
		return nil, err
	}
	if matchesETag(params.IfNoneMatch.Or(""), etag) {
		return &formsapi.FormConfigReadNotModified{CacheControl: configCache, ETag: etag}, nil
	}
	return &formsapi.FormConfigHeaders{
		AccessControlExposeHeaders: "Age, Date", CacheControl: configCache, ETag: etag, Response: response,
	}, nil
}

func (h handlers) FormContentRead(ctx context.Context, params formsapi.FormContentReadParams) (formsapi.FormContentReadRes, error) {
	scope, _, err := h.keys.FormWorkspace(ctx, params.Key)
	if err != nil {
		return nil, err
	}
	content, err := h.forms.PublicVersion(ctx, scope, convert.Key(params.ID), convert.Key(params.Version))
	if err != nil {
		return nil, err
	}
	response := converter.PublishedContent(content)
	etag, err := etagOf(&response)
	if err != nil {
		return nil, err
	}
	if matchesETag(params.IfNoneMatch.Or(""), etag) {
		return &formsapi.FormContentReadNotModified{CacheControl: contentCache, ETag: etag}, nil
	}
	return &formsapi.PublishedFormContentHeaders{CacheControl: contentCache, ETag: etag, Response: response}, nil
}

func (h handlers) FormPreviewRead(ctx context.Context, req *formsapi.FormPreviewInput) (*formsapi.FormPreviewContent, error) {
	scope, _, err := h.keys.FormWorkspace(ctx, req.Key)
	if err != nil {
		return nil, err
	}
	content, err := h.forms.ReadPreview(ctx, scope, req.Token)
	if err != nil {
		return nil, err
	}
	return new(converter.PreviewContent(content)), nil
}

func (h handlers) FormAudienceRefusalCreate(ctx context.Context, req *formsapi.FormAudienceRefusalInput) ([]formsapi.EntityID, error) {
	if _, err := h.collectAuth(ctx, req.Key); err != nil {
		return nil, err
	}
	return []formsapi.EntityID{}, nil
}

func (h handlers) FormAudienceGrantCreate(ctx context.Context, req *formsapi.FormAudienceGrantInput) ([]formsapi.EntityID, error) {
	ctx, err := h.collectAuth(ctx, req.Key)
	if err != nil {
		return nil, err
	}
	ids, err := h.forms.EligibleForms(ctx, auth.CollectScoped(ctx), req.VisitorID, convert.Keys(req.Versions))
	return convert.IDs[formsapi.EntityID](ids), err
}

func (h handlers) FormChallengeCreate(ctx context.Context, params formsapi.FormChallengeCreateParams) (*formsapi.FormChallenge, error) {
	ctx, err := h.collectAuth(ctx, params.Key)
	if err != nil {
		return nil, err
	}
	challenge, err := h.submissions.Challenge(ctx, auth.CollectScoped(ctx), converter.Filling(params))
	if err != nil {
		return nil, err
	}
	out := converter.Challenge(challenge)
	return &out, nil
}

func (h handlers) FormSubmissionCreate(ctx context.Context, req *formsapi.FormSubmitInput) (*formsapi.FormSubmission, error) {
	ctx, err := h.collectAuth(ctx, req.Key)
	if err != nil {
		return nil, err
	}
	err = h.submissions.Accept(ctx, auth.CollectScoped(ctx), converter.Submission(*req))
	if typo, ok := errors.AsType[*onsiteforms.EmailTypoError](err); ok {
		return &formsapi.FormSubmission{
			Outcome:        formsapi.FormSubmissionOutcomeEmailSuggestion,
			SuggestedEmail: formsapi.NewOptEmailAddress(formsapi.EmailAddress(typo.SuggestedEmail)),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return &formsapi.FormSubmission{Outcome: formsapi.FormSubmissionOutcomeAccepted}, nil
}

func (h handlers) collectAuth(ctx context.Context, key string) (context.Context, error) {
	return h.keys.Authenticate(ctx, key)
}

// NewError answers a handler failure with this surface’s Problem Details.
func (handlers) NewError(ctx context.Context, err error) *formsapi.ProblemDetailsStatusCodeWithHeaders {
	return formerror.NewError(ctx, err)
}

func etagOf(response json.Marshaler) (string, error) {
	body, err := response.MarshalJSON()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`"%x"`, sha256.Sum256(body)), nil
}

func matchesETag(ifNoneMatch, etag string) bool {
	for token := range strings.SplitSeq(ifNoneMatch, ",") {
		value := strings.TrimSpace(token)
		if value == "*" || strings.TrimPrefix(value, "W/") == etag {
			return true
		}
	}
	return false
}
