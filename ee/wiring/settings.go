package wiring

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
)

//go:generate go tool envdoc -types Environment -output ../CONFIGURATION.md -edit

// Settings are the Edition's own configuration, beside the core's (config.Config): the variables of its
// Environment, and the bounds no variable sets (ADR 0392), which a test changes to reach one with a
// handful of rows.
type Settings struct {
	Environment

	// AnalyticsStoreLag is how far behind the Events the Analytics store may be for the app to read
	// from it; a store further behind is skipped and Postgres answers.
	AnalyticsStoreLag time.Duration
	// AnalyticsStoreTimeout is how long the app waits for the Analytics store before Postgres answers.
	AnalyticsStoreTimeout time.Duration
	// Abuse are the limits the abuse detector judges by (ADR 0026).
	Abuse abusedetector.Limits
}

// Environment is every variable the Edition reads besides the core's.
type Environment struct {
	// The Enterprise Edition license key (ADR 0014), a JWT signed with Ed25519. Empty runs the free
	// core. An expired key also runs the free core and logs a warning (ADR 0035); a malformed key or
	// one whose signature does not verify stops the start.
	LicenseKey string `env:"SPHERICON_LICENSE_KEY"`
	// The address of the Analytics store (ADR 0347), such as `http://analytics-store:8090`. With the
	// `analytics_store` license feature, Segment previews and counts read their Event tests from it;
	// empty, or without the feature, Postgres answers them.
	AnalyticsStoreURL string `env:"SPHERICON_ANALYTICS_STORE_URL"`
	// The shared token the app sends the Analytics store, which must be the store's own
	// `SPHERICON_ANALYTICS_STORE_TOKEN`.
	AnalyticsStoreToken string `env:"SPHERICON_ANALYTICS_STORE_TOKEN"`
}

// LoadSettings reads the Edition's settings from the process environment.
func LoadSettings() (*Settings, error) {
	e, err := env.ParseAs[Environment]()
	if err != nil {
		return nil, fmt.Errorf("read the environment: %w", err)
	}
	return &Settings{
		Environment:           e,
		AnalyticsStoreLag:     15 * time.Minute,
		AnalyticsStoreTimeout: 3 * time.Second,
		Abuse:                 abusedetector.DefaultLimits(),
	}, nil
}

// Variables are the names under the core's prefix that a program of the Edition may find in its
// environment besides the core's: those of Environment, and what the Analytics store, a process of its
// own, reads from an environment it may share with the app.
func Variables() []string {
	params, err := env.GetFieldParams(&Environment{})
	if err != nil {
		// The struct's tags are fixed at compile time; a malformed one fails LoadSettings too.
		panic("wiring: read the env tags: " + err.Error())
	}
	return append(lo.Map(params, func(p env.FieldParams, _ int) string { return p.Key }),
		"SPHERICON_ANALYTICS_STORE_ADDR",
		"SPHERICON_ANALYTICS_STORE_DIR",
		"SPHERICON_ANALYTICS_STORE_MAX_OPEN_FILES",
		"SPHERICON_ANALYTICS_STORE_MEMORY_LIMIT",
		"SPHERICON_ANALYTICS_STORE_SWEEP",
		"SPHERICON_ANALYTICS_STORE_THREADS",
	)
}
