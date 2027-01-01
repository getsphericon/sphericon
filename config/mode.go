package config

import (
	"fmt"
	"strings"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
)

// Mode is the kind of deployment an Instance is (ADR 0060). It alone decides what differs
// between a self-hosted Instance and the SaaS; no separate setting does.
type Mode string

const (
	// ModeSelfHosted is the default: one company's Instance, run by its Self-hoster.
	ModeSelfHosted Mode = "selfhosted"
	// ModeSaaS is the Instance the platform runs for many customers.
	ModeSaaS Mode = "saas"
)

// UnmarshalText reads SPHERICON_MODE, in any case: anything but a known value is an error, so a
// typo never starts an Instance in the wrong Mode.
func (m *Mode) UnmarshalText(text []byte) error {
	if err := oneOf(m, strings.ToLower(string(text)), ModeSelfHosted, ModeSaaS); err != nil {
		return fmt.Errorf("SPHERICON_MODE %w", err)
	}
	return nil
}

// SaaS reports whether the Mode is saas.
func (m Mode) SaaS() bool { return m == ModeSaaS }

// ApplyMode sets the Mode and every setting it decides (ADR 0060). Load calls it; a test calls it
// to run a built Config in the other Mode.
func (c *Config) ApplyMode(m Mode) {
	c.Mode = m
	c.ReleaseCheck = !m.SaaS()
	c.RequireEmailVerification = m.SaaS()
	c.SignupSurvey = m.SaaS()
	c.Telemetry = nil
	if m.SaaS() {
		// The saas Mode sends no Telemetry report and locks the setting off (ADR 0032).
		c.Telemetry = new(false)
	}
}

// IsDevBuild is whether the server is a developer's own (ADR 0060): it runs in a development or test
// env, and is no release build. SPHERICON_ENV alone would let anyone who sets it to development have
// what only a developer may, and the build's version, which only a release carries, closes that.
func (c *Config) IsDevBuild() bool { return c.IsDev && !releaseBuild() }

// MigratesFromThePage is whether the server starts on a database that has not run its migrations
// and lets the error page run them (ADR 0033): a developer's own (IsDevBuild). Such a
// server answers 503 until the migrations run.
func (c *Config) MigratesFromThePage() bool { return c.IsDevBuild() }

// TrackingProbeAllow is what the serving check of a Tracking domain may reach although the address is private or
// loopback: a customer's DNS names that host, so nothing, except in a developer's own build (IsDevBuild), whose dev
// stack has its edge on loopback.
func (c *Config) TrackingProbeAllow() webhook.Allowlist {
	if c.IsDevBuild() {
		return c.OutboundAllow
	}
	return webhook.Allowlist{}
}

// releaseBuild reports whether the binary is a release, whose version only a release carries.
func releaseBuild() bool { return buildinfo.IsRelease(buildinfo.Current().Version) }
