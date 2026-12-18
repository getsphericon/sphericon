package server

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/getsphericon/sphericon/ent/onsiteformdailyfigures"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	formsapi "github.com/getsphericon/sphericon/gen/forms"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/server/formresources"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

const (
	formPrefix      = "/forms"
	formDisplayPath = formPrefix + "/display.js"

	formConfigCache  = "public, max-age=60, must-revalidate"
	formContentCache = "public, max-age=3600, immutable"
)

type formHandlers struct {
	keys        *auth.CollectSecurityHandler
	forms       *onsiteforms.Module
	submissions *onsiteforms.Submissions
	resources   formresources.Converter
}

var _ formsapi.Handler = formHandlers{}

func newFormAPI(keys *auth.CollectSecurityHandler, forms *onsiteforms.Module, submissions *onsiteforms.Submissions) (http.Handler, error) {
	srv, err := formsapi.NewServer(formHandlers{keys: keys, forms: forms, submissions: submissions, resources: &formresources.ConverterImpl{}},
		formsapi.WithPathPrefix(formPrefix), formsapi.WithErrorHandler(problem.ErrorHandler),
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

func (h formHandlers) FormConfigRead(ctx context.Context, params formsapi.FormConfigReadParams) (formsapi.FormConfigReadRes, error) {
	scope, required, err := h.keys.FormWorkspace(ctx, params.Key)
	if err != nil {
		return nil, err
	}
	forms, err := h.forms.PublicList(ctx, scope)
	if err != nil {
		return nil, err
	}
	response := formsapi.FormConfig{RequireTrackerConsent: required, Forms: h.resources.PublishedForms(forms)}
	etag, err := formETag(&response)
	if err != nil {
		return nil, err
	}
	if matchesFormETag(params.IfNoneMatch.Or(""), etag) {
		return &formsapi.FormConfigReadNotModified{CacheControl: formConfigCache, ETag: etag}, nil
	}
	return &formsapi.FormConfigHeaders{
		AccessControlExposeHeaders: "Age, Date", CacheControl: formConfigCache, ETag: etag, Response: response,
	}, nil
}

func (h formHandlers) FormContentRead(ctx context.Context, params formsapi.FormContentReadParams) (formsapi.FormContentReadRes, error) {
	scope, _, err := h.keys.FormWorkspace(ctx, params.Key)
	if err != nil {
		return nil, err
	}
	content, err := h.forms.PublicVersion(ctx, scope, convert.Key(params.ID), convert.Key(params.Version))
	if err != nil {
		return nil, err
	}
	response := h.resources.PublishedContent(content)
	etag, err := formETag(&response)
	if err != nil {
		return nil, err
	}
	if matchesFormETag(params.IfNoneMatch.Or(""), etag) {
		return &formsapi.FormContentReadNotModified{CacheControl: formContentCache, ETag: etag}, nil
	}
	return &formsapi.PublishedFormContentHeaders{CacheControl: formContentCache, ETag: etag, Response: response}, nil
}

func (h formHandlers) FormPreviewRead(ctx context.Context, req *formsapi.FormPreviewInput) (*formsapi.FormPreviewContent, error) {
	scope, _, err := h.keys.FormWorkspace(ctx, req.Key)
	if err != nil {
		return nil, err
	}
	content, err := h.forms.ReadPreview(ctx, scope, req.Token)
	if err != nil {
		return nil, err
	}
	return new(h.resources.PreviewContent(content)), nil
}

func (h formHandlers) FormAudienceRead(ctx context.Context, req *formsapi.FormAudienceInput) ([]formsapi.EntityId, error) {
	if !req.Granted {
		return nil, errTrackerGrantRequired
	}
	ctx, err := h.collectAuth(ctx, req.Key)
	if err != nil {
		return nil, err
	}
	ids, err := h.forms.EligibleForms(ctx, auth.CollectScoped(ctx), req.VisitorId, convert.Keys(req.Versions))
	return convert.IDs[formsapi.EntityId](ids), err
}

func (h formHandlers) FormChallengeCreate(ctx context.Context, params formsapi.FormChallengeCreateParams) (*formsapi.FormChallenge, error) {
	ctx, err := h.collectAuth(ctx, params.Key)
	if err != nil {
		return nil, err
	}
	challenge, err := h.submissions.Challenge(ctx, auth.CollectScoped(ctx), formFilling(params.ID, params.Version, params.SubmissionId))
	if err != nil {
		return nil, err
	}
	out := h.resources.Challenge(challenge)
	return &out, nil
}

func (h formHandlers) FormSubmitCreate(ctx context.Context, req *formsapi.FormSubmitInput) (formsapi.FormSubmitCreateRes, error) {
	ctx, err := h.collectAuth(ctx, req.Key)
	if err != nil {
		return nil, err
	}
	var device onsiteformdailyfigures.Device
	if value, ok := req.Device.Get(); ok {
		device = h.resources.Device(value)
	}
	submission := onsiteforms.Submission{
		Filling: formFilling(req.ID, req.Version, req.SubmissionId), Proof: h.resources.Proof(req.Proof),
		Email: string(req.Email.Or("")), VisitorID: req.VisitorId.Or(""),
		ReviewedEmail: string(req.ReviewedEmail.Or("")),
		Device:        device,
		Context:       formResponseContext(req.Context.Value),
	}
	if value, ok := req.FirstName.Get(); ok {
		submission.FirstName = &value
	}
	if value, ok := req.Permission.Get(); ok {
		submission.Permission = &value
	}
	err = h.submissions.Accept(ctx, auth.CollectScoped(ctx), submission)
	if typo, ok := errors.AsType[*onsiteforms.EmailTypoError](err); ok {
		return &formsapi.FormEmailTypo{SuggestedEmail: formsapi.EmailAddress(typo.SuggestedEmail)}, nil
	}
	if err != nil {
		return nil, err
	}
	return &formsapi.FormSubmitCreateNoContent{}, nil
}

func formResponseContext(value formsapi.FormResponseContext) onsiteforms.ResponseContext {
	campaign := value.EntryCampaign.Value
	return onsiteforms.ResponseContext{
		Page: value.Page.Or(""), EntryReferrer: value.EntryReferrer.Or(""),
		EntryCampaign: onsiteformdef.EntryCampaign{
			Source: campaign.Source.Or(""), Medium: campaign.Medium.Or(""),
			Campaign: campaign.Campaign.Or(""), Term: campaign.Term.Or(""), Content: campaign.Content.Or(""),
		},
	}
}

func (h formHandlers) collectAuth(ctx context.Context, key string) (context.Context, error) {
	return h.keys.HandleApiKeyAuth(ctx, "", collectapi.ApiKeyAuth{APIKey: key})
}

func formFilling(id, version formsapi.EntityId, submissionID string) onsiteforms.Filling {
	return onsiteforms.Filling{ID: convert.Key(id), Version: convert.Key(version), FillingID: submissionID}
}

var errTrackerGrantRequired = errors.New("form audience requires Tracker consent")

func (formHandlers) NewError(ctx context.Context, err error) *formsapi.ProblemDetailsStatusCodeWithHeaders {
	switch {
	case errors.Is(err, errTrackerGrantRequired):
		err = &problem.Error{Status: http.StatusForbidden, Detail: err.Error()}
	case errors.Is(err, auth.ErrUnauthorized):
		err = &problem.Error{Status: http.StatusNotFound, Detail: http.StatusText(http.StatusNotFound)}
	case errors.Is(err, onsiteforms.ErrProof), errors.Is(err, onsiteforms.ErrAnswers):
		err = &problem.Error{Status: http.StatusBadRequest, Detail: err.Error()}
	case errors.Is(err, onsiteforms.ErrSubmissionClosed):
		err = &problem.Error{Status: http.StatusGone, Detail: "This form is no longer accepting submissions."}
	}
	return problem.Forms(ctx, err)
}

func formETag(response json.Marshaler) (string, error) {
	body, err := response.MarshalJSON()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`"%x"`, sha256.Sum256(body)), nil
}

func matchesFormETag(ifNoneMatch, etag string) bool {
	for token := range strings.SplitSeq(ifNoneMatch, ",") {
		value := strings.TrimSpace(token)
		if value == "*" || strings.TrimPrefix(value, "W/") == etag {
			return true
		}
	}
	return false
}
