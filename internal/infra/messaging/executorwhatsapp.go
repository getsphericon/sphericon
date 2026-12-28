package messaging

import (
	"context"
	"errors"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/types/known/durationpb"
)

// WhatsAppExecutor is what a provider executor does for WhatsApp.
type WhatsAppExecutor interface {
	providerexec.WhatsAppExecutor
	providerexec.WhatsAppTemplateLister
}

// ExecutorWhatsAppSender sends app-rendered WhatsApp templates through the selected provider
// executor.
type ExecutorWhatsAppSender struct {
	Settings      map[string]string
	Authorization AccountAuthorization
	Executor      WhatsAppExecutor
}

var whatsAppMediaKinds = map[WhatsAppMediaKind]v1.WhatsAppMediaKind{
	WhatsAppImage:    v1.WhatsAppMediaKind_WHATS_APP_MEDIA_KIND_IMAGE,
	WhatsAppVideo:    v1.WhatsAppMediaKind_WHATS_APP_MEDIA_KIND_VIDEO,
	WhatsAppDocument: v1.WhatsAppMediaKind_WHATS_APP_MEDIA_KIND_DOCUMENT,
}

func protoParameter(p WhatsAppParameter) *v1.WhatsAppParameter {
	return &v1.WhatsAppParameter{Name: p.Name, Text: p.Text}
}

func protoTemplate(msg WhatsAppMessage) *v1.WhatsAppTemplate {
	out := &v1.WhatsAppTemplate{Name: msg.Template, Language: msg.Language}
	for _, p := range msg.Body {
		out.BodyParameters = append(out.BodyParameters, protoParameter(p))
	}
	switch {
	case msg.HeaderText != nil:
		out.Header = &v1.WhatsAppTemplate_HeaderText{HeaderText: protoParameter(*msg.HeaderText)}
	case msg.HeaderMedia != nil:
		out.Header = &v1.WhatsAppTemplate_HeaderMedia{HeaderMedia: &v1.WhatsAppMedia{
			Kind: whatsAppMediaKinds[msg.HeaderMedia.Kind], Link: msg.HeaderMedia.Link,
		}}
	}
	for _, b := range msg.Buttons {
		out.UrlButtons = append(out.UrlButtons, &v1.WhatsAppURLButton{Index: uint32(max(b.Index, 0)), ParameterName: b.Name, Suffix: b.Suffix}) //nolint:gosec // a template's buttons are few
	}
	return out
}

// Send hands the template to the provider. A send whose answer never came is ErrAmbiguous; a
// refusal is a *WhatsAppError that says whom it concerns, or the capacity sentinel of a rate
// signal or a failure of the executor.
func (s ExecutorWhatsAppSender) Send(ctx context.Context, msg WhatsAppMessage) (WhatsAppSent, error) {
	reply, err := s.Executor.SendWhatsApp(ctx, &v1.SendWhatsAppRequest{
		ProviderId:      string(s.Authorization.Provider),
		SettingsVersion: s.Authorization.SettingsVersion,
		Credentials:     s.Authorization.Credentials,
		Settings:        s.Settings,
		To:              msg.To,
		Template:        protoTemplate(msg),
	})
	if err != nil {
		return WhatsAppSent{}, CallError(err)
	}
	switch reply.GetOutcome() {
	case v1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		if id := reply.GetMessageId(); id != "" {
			return WhatsAppSent{ID: id}, nil
		}
	case v1.SendOutcome_SEND_OUTCOME_REFUSED:
		return WhatsAppSent{}, whatsAppRefusal(reply.GetDiagnostic(), reply.GetFailureKind(), int(reply.GetErrorCode()), reply.GetRetryAfter())
	case v1.SendOutcome_SEND_OUTCOME_UNSPECIFIED, v1.SendOutcome_SEND_OUTCOME_UNCONFIRMED:
		// Neither verdict provides a confirmed provider message ID.
	}
	return WhatsAppSent{}, diagnosticError(ErrAmbiguous, reply.GetDiagnostic())
}

// whatsAppRefusal reads a definite refusal by its diagnostic first: a message Meta withholds comes
// with the failure kind of a rate signal and must not be retried, and a refused sender with that of
// a permission, which would hold the whole account.
func whatsAppRefusal(diagnostic v1.Diagnostic, kind v1.FailureKind, code int, asked *durationpb.Duration) error {
	refused := func(refusal WhatsAppRefusal) error { return &WhatsAppError{Code: code, Refusal: refusal} }
	switch diagnostic { //nolint:exhaustive // every other diagnostic is read by its failure kind
	case v1.Diagnostic_DIAGNOSTIC_UNAUTHORIZED, v1.Diagnostic_DIAGNOSTIC_FORBIDDEN:
		return refused(WhatsAppRefusedAccount)
	case v1.Diagnostic_DIAGNOSTIC_SENDER_REFUSED, v1.Diagnostic_DIAGNOSTIC_SENDER_CONFIGURATION,
		v1.Diagnostic_DIAGNOSTIC_INVALID_SETTINGS:
		return refused(WhatsAppRefusedNumber)
	case v1.Diagnostic_DIAGNOSTIC_TEMPLATE_UNAVAILABLE:
		return refused(WhatsAppRefusedTemplate)
	case v1.Diagnostic_DIAGNOSTIC_MARKETING_STOPPED:
		return refused(WhatsAppRefusedMarketingStopped)
	case v1.Diagnostic_DIAGNOSTIC_RECIPIENT_LIMITED:
		return refused(WhatsAppRefusedLimit)
	case v1.Diagnostic_DIAGNOSTIC_UNSUPPORTED_PROVIDER, v1.Diagnostic_DIAGNOSTIC_PROVIDER_UNAVAILABLE,
		v1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED, v1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE,
		v1.Diagnostic_DIAGNOSTIC_QUOTA_EXCEEDED, v1.Diagnostic_DIAGNOSTIC_THROTTLED,
		v1.Diagnostic_DIAGNOSTIC_TRANSPORT_FAILURE, v1.Diagnostic_DIAGNOSTIC_PROVIDER_TRANSPORT:
		return executorRefusal(diagnostic, kind, asked)
	}
	switch kind {
	case v1.FailureKind_FAILURE_KIND_AUTHENTICATION, v1.FailureKind_FAILURE_KIND_PERMISSION:
		return refused(WhatsAppRefusedAccount)
	case v1.FailureKind_FAILURE_KIND_QUOTA, v1.FailureKind_FAILURE_KIND_THROTTLED, v1.FailureKind_FAILURE_KIND_UNSUPPORTED:
		return executorRefusal(diagnostic, kind, asked)
	case v1.FailureKind_FAILURE_KIND_CONTENT, v1.FailureKind_FAILURE_KIND_VALIDATION:
		return refused(WhatsAppRefusedContent)
	default:
		return refused(WhatsAppRefusedRecipient)
	}
}

// WhatsAppStatusRefusal is whom a failed status of a message concerns, read from what the adapter
// says of it exactly as a refused send is; "" when it says nothing of that.
func WhatsAppStatusRefusal(diagnostic v1.Diagnostic, kind v1.FailureKind, code int) WhatsAppRefusal {
	if refused, ok := errors.AsType[*WhatsAppError](whatsAppRefusal(diagnostic, kind, code, nil)); ok {
		return refused.Refusal
	}
	return ""
}

// Templates reads the templates of the sender's Messaging account.
func (s ExecutorWhatsAppSender) Templates(ctx context.Context) ([]WhatsAppTemplate, error) {
	reply, err := s.Executor.ListWhatsAppTemplates(ctx, &v1.ListWhatsAppTemplatesRequest{
		ProviderId:      string(s.Authorization.Provider),
		SettingsVersion: s.Authorization.SettingsVersion,
		Credentials:     s.Authorization.Credentials,
		Settings:        s.Settings,
	})
	if err != nil {
		return nil, diagnosticError(ErrNotAnswering, v1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE)
	}
	if err := templatesRefusal(reply.GetIssue()); err != nil {
		return nil, err
	}
	out := make([]WhatsAppTemplate, 0, len(reply.GetTemplates()))
	for _, t := range reply.GetTemplates() {
		out = append(out, templateOf(t))
	}
	return out, nil
}

// templatesRefusal is why the templates were not read, nil when they were.
func templatesRefusal(issue *v1.Issue) error {
	refusal := WhatsAppRefusedNumber
	switch issue.GetKind() {
	case v1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		return nil
	case v1.IssueKind_ISSUE_KIND_THROTTLED, v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE:
		return ErrBusy
	case v1.IssueKind_ISSUE_KIND_UNSUPPORTED:
		return ErrNoProvider
	case v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED:
		refusal = WhatsAppRefusedAccount
	case v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED:
	}
	return &WhatsAppError{Code: int(issue.GetErrorCode()), Refusal: refusal}
}

var whatsAppButtonKinds = map[v1.WhatsAppButtonKind]WhatsAppButtonKind{
	v1.WhatsAppButtonKind_WHATS_APP_BUTTON_KIND_URL:          WhatsAppButtonURL,
	v1.WhatsAppButtonKind_WHATS_APP_BUTTON_KIND_PHONE_NUMBER: WhatsAppButtonPhoneNumber,
	v1.WhatsAppButtonKind_WHATS_APP_BUTTON_KIND_QUICK_REPLY:  WhatsAppButtonQuickReply,
}

func variablesOf(in []*v1.WhatsAppTemplateVariable) []WhatsAppTemplateVariable {
	out := make([]WhatsAppTemplateVariable, 0, len(in))
	for _, v := range in {
		out = append(out, WhatsAppTemplateVariable{Placeholder: v.GetPlaceholder(), ParameterName: v.GetParameterName()})
	}
	return out
}

func templateOf(t *v1.WhatsAppTemplateDefinition) WhatsAppTemplate {
	out := WhatsAppTemplate{
		Name: t.GetName(), Language: t.GetLanguage(), Category: t.GetCategory(), Status: t.GetStatus(),
		Body:     WhatsAppTemplateText{Text: t.GetBody().GetText(), Variables: variablesOf(t.GetBody().GetVariables())},
		Footer:   t.GetFooter(),
		Buttons:  make([]WhatsAppTemplateButton, 0, len(t.GetButtons())),
		Fillable: t.GetFillable(),
	}
	if header := t.GetHeader(); header != nil {
		out.Header = &WhatsAppTemplateHeader{Text: header.GetText(), Variables: variablesOf(header.GetVariables())}
		for kind, proto := range whatsAppMediaKinds {
			if proto == header.GetMediaKind() {
				out.Header.MediaKind = &kind
			}
		}
	}
	for _, b := range t.GetButtons() {
		kind, ok := whatsAppButtonKinds[b.GetKind()]
		if !ok {
			kind = WhatsAppButtonOther
		}
		out.Buttons = append(out.Buttons, WhatsAppTemplateButton{
			Index: int(b.GetIndex()), Kind: kind, Text: b.GetText(), URL: b.GetUrl(),
			PhoneNumber: b.GetPhoneNumber(), Variables: variablesOf(b.GetVariables()),
		})
	}
	return out
}
