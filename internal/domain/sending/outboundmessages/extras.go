package outboundmessages

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/outboundmessagesbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// maxAttachmentBytes bounds the files of one email together. The provider executor takes 3 MiB of
// MIME (integrations.MaxEmailMIMEBytes), and base64 in lines makes 2 MiB of files 2.7 MiB of it; the
// rest is for the body.
const maxAttachmentBytes = 2 << 20

// maxFilenameBytes bounds a file's name as filesystems do. A header writes a byte outside ASCII as three
// characters on one line, and RFC 5322 takes 998 in a line.
const maxFilenameBytes = 255

var (
	// ErrTransactionalTrackedCopies: a link and a pixel name one Message, so an open by the holder of
	// a copy would be recorded as the destination's (ADR 0397).
	ErrTransactionalTrackedCopies = validation.RefuseField(fieldname.Track, "transactional: an email with copies cannot be tracked", i18n.ErrorsTransactionalTrackedCopies)
	// ErrAttachmentsTooLarge: the files are over maxAttachmentBytes together.
	ErrAttachmentsTooLarge = validation.RefuseField(fieldname.Attachments, "transactional: the attachments are too large", i18n.ErrorsAttachmentsTooLarge)
	// ErrAttachmentNameTooLong: a name is over maxFilenameBytes.
	ErrAttachmentNameTooLong = validation.RefuseField(fieldname.Attachments, "transactional: an attachment's name is too long", i18n.ErrorsAttachmentNameTooLong)
	// ErrAttachmentTypeRefused: mailbox providers refuse mail with a file of this type.
	ErrAttachmentTypeRefused = validation.RefuseField(fieldname.Attachments, "transactional: attachment type refused", i18n.ErrorsAttachmentTypeRefused)
)

// refusedExtensions are the file types Gmail refuses mail with
// (https://support.google.com/mail/answer/6590); other mailbox providers refuse much the same. A
// message with one is refused here with a reason, since it would bounce, which counts against the
// Sending domain.
var refusedExtensions = strings.Fields(`.ade .adp .apk .appx .appxbundle .bat .cab .chm .cmd .com .cpl
	.diagcab .diagcfg .diagpkg .dll .dmg .ex .ex_ .exe .hta .img .ins .iso .isp .jar .jnlp .js .jse .lib
	.lnk .mde .mjs .msc .msi .msix .msixbundle .msp .mst .nsh .pif .ps1 .scr .sct .shb .sys .vb .vbe .vbs
	.vhd .vxd .wsc .wsf .wsh .xll`)

// EmailExtras are what a Transactional email carries beyond its Template (ADR 0397): where a reply
// goes, who gets a copy and the files. The Outbound message keeps none of them.
type EmailExtras struct {
	ReplyTo     string
	Cc, Bcc     []string
	Attachments []messaging.Attachment
}

// extrasOf is the extras of a request to dest, or why they cannot be sent.
func extrasOf(req TransactionalRequest, dest string) (EmailExtras, error) {
	extras := EmailExtras{Attachments: req.Attachments}
	if req.ReplyTo != nil {
		replyTo, err := validation.ParseEmail(fieldname.ReplyTo, *req.ReplyTo)
		if err != nil {
			return EmailExtras{}, err
		}
		extras.ReplyTo = replyTo.String()
	}
	// Each address gets the email once, in the most open place it was named in.
	named := []string{dest}
	var err error
	if extras.Cc, err = copiesOf(fieldname.Cc, req.Cc, &named); err != nil {
		return EmailExtras{}, err
	}
	if extras.Bcc, err = copiesOf(fieldname.Bcc, req.Bcc, &named); err != nil {
		return EmailExtras{}, err
	}
	if req.Track && len(named) > 1 {
		return EmailExtras{}, ErrTransactionalTrackedCopies
	}
	return extras, checkAttachments(req.Attachments)
}

// copiesOf is the addresses of raw not in named yet, which it adds them to.
func copiesOf(field string, raw []string, named *[]string) ([]string, error) {
	if err := validation.Items(field, len(raw), 0, outboundmessagesbounds.EmailCopiesMaxItems); err != nil {
		return nil, err
	}
	var copies []string
	for _, r := range raw {
		address, err := validation.ParseEmail(field, r)
		if err != nil {
			return nil, err
		}
		if slices.Contains(*named, address.String()) {
			continue
		}
		*named = append(*named, address.String())
		copies = append(copies, address.String())
	}
	return copies, nil
}

func checkAttachments(files []messaging.Attachment) error {
	if err := validation.Items(fieldname.Attachments, len(files), 0, outboundmessagesbounds.EmailAttachmentsMaxItems); err != nil {
		return err
	}
	total := 0
	for _, f := range files {
		if err := checkAttachmentLabels(f); err != nil {
			return err
		}
		// Windows drops trailing dots and spaces of a name, so "a.exe." opens as a.exe.
		if slices.Contains(refusedExtensions, strings.ToLower(filepath.Ext(strings.TrimRight(f.Filename, ". ")))) {
			return ErrAttachmentTypeRefused.With(i18n.Raw(f.Filename))
		}
		total += len(f.Content)
	}
	if total > maxAttachmentBytes {
		return ErrAttachmentsTooLarge
	}
	return nil
}

// checkAttachmentLabels checks what the headers of a file's part say of it.
func checkAttachmentLabels(f messaging.Attachment) error {
	if err := validation.Length(fieldname.Attachments, f.Filename, outboundmessagesbounds.AttachmentFilenameMinLength, outboundmessagesbounds.AttachmentFilenameMaxLength); err != nil {
		return err
	}
	if len(f.Filename) > maxFilenameBytes {
		return ErrAttachmentNameTooLong
	}
	if f.ContentType == "" {
		return nil
	}
	if err := validation.MaxLength(fieldname.Attachments, f.ContentType, outboundmessagesbounds.AttachmentContentTypeMaxLength); err != nil {
		return err
	}
	return validation.Pattern(fieldname.Attachments, f.ContentType, outboundmessagesbounds.AttachmentContentTypePattern)
}

// addExtras puts the request's extras on the rendered email. A copy is mail to its address, so
// Suppression holds for it as for the destination (ADR 0001): one it forbids is left out.
func (m *Module) addExtras(ctx context.Context, s *scoped.Scoped, out *messaging.EmailMessage, in rendering) error {
	extras := in.req.Extras
	out.ReplyTo, out.Attachments = extras.ReplyTo, extras.Attachments
	var err error
	if out.Cc, err = m.eligibleCopies(ctx, s, in, extras.Cc); err != nil {
		return err
	}
	out.Bcc, err = m.eligibleCopies(ctx, s, in, extras.Bcc)
	return err
}

// eligibleCopies is the addresses of copies that Send-eligibility allows the message for.
func (m *Recipients) eligibleCopies(ctx context.Context, s *scoped.Scoped, in rendering, copies []string) ([]string, error) {
	var eligible []string
	for _, address := range copies {
		decision, err := m.eligibility.Check(ctx, s, eligibility.CheckInput{
			Channel: in.req.Channel(), Destination: address, Mode: in.req.Mode().Captured(!in.delivers),
		})
		if err != nil {
			return nil, fmt.Errorf("outbound: check a copy: %w", err)
		}
		if decision.Eligible {
			eligible = append(eligible, address)
		}
	}
	return eligible, nil
}

// spendCopies takes the Provider limit's tokens for the copies of the rendered message: a provider
// counts each address of an email, and reserve took a token for the Destination. They are part of the
// one call that hands the email over, so spent settles them with it.
func (call *send) spendCopies(ctx context.Context, s *scoped.Scoped, rendered any, route Route, messageID int64, spent *spending) {
	email, ok := rendered.(messaging.EmailMessage)
	if !ok {
		return
	}
	for range len(email.Cc) + len(email.Bcc) {
		spent.call = append(spent.call, call.m.spendCall(ctx, s, route, messageID))
	}
}
