package testhelper

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
)

// WindowsAsRead are the Sending windows as a replacement of the rules names them: those read, kept.
func WindowsAsRead(windows []sendingwindow.Setting) []sendingwindow.SettingInput {
	return lo.Map(windows, func(w sendingwindow.Setting, _ int) sendingwindow.SettingInput {
		return sendingwindow.SettingInput{Channel: w.Channel, Country: w.Country, Days: w.Days()}
	})
}
