package testhelper

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
)

// WindowsAsRead are the Sending windows as a replacement of the rules names them: those read, kept.
func WindowsAsRead(windows []workspaces.SendingWindow) []workspaces.SendingWindowInput {
	return lo.Map(windows, func(w workspaces.SendingWindow, _ int) workspaces.SendingWindowInput {
		return workspaces.SendingWindowInput{Channel: w.Channel, Country: w.Country, Days: w.Days()}
	})
}
