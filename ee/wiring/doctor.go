package wiring

import (
	"errors"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/internal/doctor"
)

// CheckLicense is `sphericon doctor`'s line on the License key's state, the way the server judges
// it (ADR 0035).
func CheckLicense(cfg *config.Config, now time.Time) doctor.Check {
	const name = "license key"
	settings, err := LoadSettings()
	if err != nil {
		return doctor.Check{Name: name, Status: doctor.Fail, Detail: err.Error()}
	}
	l, err := licensekey.Parse(settings.LicenseKey, licensekey.VerifyingKey(cfg.IsDevBuild()), now)
	if errors.Is(err, licensekey.ErrInvalid) {
		return doctor.Check{
			Name: name, Status: doctor.Fail,
			Detail: "SPHERICON_LICENSE_KEY is not valid, and the server refuses to start with it: " + err.Error(),
			Fix:    "Copy the key again from the license email, or unset SPHERICON_LICENSE_KEY to run the core.",
		}
	}
	if err != nil {
		return doctor.Check{Name: name, Status: doctor.Fail, Detail: err.Error()}
	}
	if at, lapsed := l.LapsedAt(); lapsed {
		return doctor.Check{
			Name: name, Status: doctor.Warn,
			Detail: "the license key expired on " + at.UTC().Format(time.DateOnly) + ": running the free core",
			Fix:    "Set a renewed key as SPHERICON_LICENSE_KEY.",
		}
	}
	if settings.LicenseKey == "" {
		return doctor.Check{Name: name, Status: doctor.Pass, Detail: "none: running the free core"}
	}
	features := make([]string, 0, len(licensekey.All()))
	for _, f := range l.Features() {
		features = append(features, string(f))
	}
	return doctor.Check{Name: name, Status: doctor.Pass, Detail: "valid: " + strings.Join(features, ", ")}
}
