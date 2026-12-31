package emailrender

import "github.com/getsphericon/sphericon/internal/kernel/i18n"

// lintMessages words each finding's code in the reader's language.
var lintMessages = map[Code]i18n.ID{
	CodeInvalidContent:        i18n.LintInvalidContent,
	CodeMissingAlt:            i18n.LintMissingAlt,
	CodeLowContrast:           i18n.LintLowContrast,
	CodeNoReplySender:         i18n.LintNoReplySender,
	CodeReservedHost:          i18n.LintReservedHost,
	CodeHiddenText:            i18n.LintHiddenText,
	CodeHiddenCharacters:      i18n.LintHiddenCharacters,
	CodeInsecureURL:           i18n.LintInsecureUrl,
	CodeURLShortener:          i18n.LintUrlShortener,
	CodeImagesOnly:            i18n.LintImagesOnly,
	CodeMissingUnsubscribeURL: i18n.LintMissingUnsubscribeUrl,
	CodeMissingPostalAddress:  i18n.LintMissingPostalAddress,
}

// MessageIn is the finding's Message in l, for the frontend; the external API and MCP answer
// Message, which is English (ADR 0381).
func (f Finding) MessageIn(l i18n.Language) string {
	id, ok := lintMessages[f.Code]
	if !ok || l == i18n.English {
		return f.Message
	}
	return i18n.TIn(l, id, nil)
}
