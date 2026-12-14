// Package telegram holds the Telegram type a table stores. What checks and renders a message
// against the catalogues is telegramrender, in the kernel.
package telegram

// Button is a link button under a message: a label and the URL it opens, shown as an inline URL
// button on a row of its own.
type Button struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}
