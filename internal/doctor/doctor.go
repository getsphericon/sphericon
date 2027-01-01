// Package doctor is `sphericon doctor`: it reads the same configuration as the server and
// judges an Instance from the outside, one Check per thing a Self-hoster can get wrong, each
// failure with the fix. It reads across Workspaces (every Sending domain, recently sent mail),
// so it holds the raw ent client like the other Instance-wide readers.
//
// Every check that reaches beyond the process (SMTP, DNS, the Instance's own URL) goes through
// a seam on Input, so a test runs the lot without a network.
package doctor

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
)

// Postgres majors the Instance supports: the oldest it runs on (postgres.MinMajor), and the newest
// the test suite runs against. The self-hosting guide on the documentation site cites the same range.
const (
	MinPostgresMajor       = postgres.MinMajor
	MaxTestedPostgresMajor = 18
)

// recentMail is how many of the newest sent messages the origin check reads.
const recentMail = 200

// dkimLookups bounds the DKIM lookups in flight at once.
const dkimLookups = 16

// Status is the verdict of one Check.
type Status string

const (
	Pass Status = "pass"
	// Warn is worth a look but does not fail the run.
	Warn Status = "warn"
	Fail Status = "fail"
	// Skip means the check does not apply to this Instance.
	Skip Status = "skip"
)

// Check is one line of the report. Fix is set on a Fail or Warn and says what to do.
type Check struct {
	Name   string `json:"name"`
	Status Status `json:"status"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

// Report is the outcome of a run.
type Report struct {
	Checks []Check `json:"checks"`
}

// Failed reports whether any check failed; warnings do not count.
func (r *Report) Failed() bool { return r.count(Fail) > 0 }

func (r *Report) count(status Status) int {
	n := 0
	for _, c := range r.Checks {
		if c.Status == status {
			n++
		}
	}
	return n
}

func (r *Report) add(name string, status Status, detail, fix string) {
	r.Checks = append(r.Checks, Check{Name: name, Status: status, Detail: detail, Fix: fix})
}

// Input is what a run reads. Config is nil, with ConfigErr set, when the configuration did
// not load; DB and Ent are nil, with DBErr set, when the database could not be opened.
type Input struct {
	Config    *config.Config
	ConfigErr error
	// UnknownVariables are the variables under our prefix that nothing reads (config.UnknownVariables).
	UnknownVariables []string

	DB    *sql.DB
	Ent   *scoped.Unscoped
	DBErr error

	Build buildinfo.Info
	Now   func() time.Time

	// ProbeSystemMail checks access to the configured account without sending a message.
	ProbeSystemMail func(ctx context.Context, cfg *config.Config) error
	// HTTP fetches the Instance's own public URL.
	HTTP *http.Client
	// License is the line on the License key of the Edition the program is built with; nil is none.
	License func(cfg *config.Config, now time.Time) Check
	// LookupTXT resolves DNS, always the real resolver outside tests (never the dev stub).
	LookupTXT domainname.TXTLookup
}

// Run performs every check. Without a configuration it reports that alone; without a database,
// each check that needs one fails by name. The checks read only Input, never another check's
// result, so they run at once and a slow network adds the longest wait, not the sum of them;
// the report keeps a fixed order all the same.
func Run(ctx context.Context, in Input) Report {
	var r Report
	if in.ConfigErr != nil || in.Config == nil {
		r.add("configuration", Fail, fmt.Sprintf("the configuration did not load: %v", in.ConfigErr),
			"Set the variable named in the message (see "+docslinks.Configuration+"), then run `sphericon doctor` again.")
		return r
	}
	r.add("configuration", Pass, "the configuration loads", "")
	if len(in.UnknownVariables) > 0 {
		r.add("unknown variables", Warn, "nothing reads "+strings.Join(in.UnknownVariables, ", "),
			"Fix the name or remove the variable: it is a typo, or a setting a release removed or renamed (see "+docslinks.Configuration+").")
	}

	sections := []func(*Report){
		func(s *Report) { checkDatabase(ctx, s, in) },
		func(s *Report) { checkSystemMail(ctx, s, in) },
		func(s *Report) { checkAppURL(ctx, s, in) },
		func(s *Report) { checkSecrets(ctx, s, in) },
		func(s *Report) { checkLicense(s, in) },
		func(s *Report) { checkDKIM(ctx, s, in) },
		func(s *Report) { checkMailOrigin(ctx, s, in) },
	}
	r.gather(len(sections), len(sections), func(part *Report, i int) { sections[i](part) })
	return r
}

// gather runs check for each of n parts, at most limit at once, each into a report of its own,
// and appends their lines in the order of the parts.
func (r *Report) gather(n, limit int, check func(part *Report, i int)) {
	parts := make([]Report, n)
	var group errgroup.Group
	group.SetLimit(limit)
	for i := range parts {
		group.Go(func() error {
			check(&parts[i], i)
			return nil
		})
	}
	_ = group.Wait() //nolint:errcheck // no check returns an error: each writes its own into its part
	for _, p := range parts {
		r.Checks = append(r.Checks, p.Checks...)
	}
}

// WriteText prints the report for a person: one line per check, the fix indented under it.
func (r *Report) WriteText(w io.Writer) {
	tags := map[Status]string{Pass: "[ ok ]", Warn: "[warn]", Fail: "[FAIL]", Skip: "[skip]"}
	for _, c := range r.Checks {
		_, _ = fmt.Fprintf(w, "%s %s: %s\n", tags[c.Status], c.Name, c.Detail)
		if c.Fix != "" {
			_, _ = fmt.Fprintf(w, "       fix: %s\n", c.Fix)
		}
	}
	failed, warned := r.count(Fail), r.count(Warn)
	_, _ = fmt.Fprintf(w, "\n%d checks, %d failed, %d warnings\n", len(r.Checks), failed, warned)
}

// WriteJSON prints the report for a monitor: {"ok": bool, "checks": [...]}.
func (r *Report) WriteJSON(w io.Writer) error {
	return json.NewEncoder(w).Encode(struct {
		Report

		OK bool `json:"ok"`
	}{OK: !r.Failed(), Report: *r})
}

// Redactor wraps w so that none of the secrets reaches it: every occurrence becomes
// "[redacted]". A value shorter than four characters is left alone, since replacing it would
// mangle ordinary text; the secrets doctor guards (keys, passwords, tokens) are far longer.
func Redactor(w io.Writer, secrets []string) io.Writer {
	var forms []string
	for _, s := range secrets {
		if len(strings.TrimSpace(s)) < 4 {
			continue
		}
		forms = append(forms, s)
		// The JSON report spells a quote or backslash escaped.
		if quoted, err := json.Marshal(s); err == nil {
			forms = append(forms, string(quoted[1:len(quoted)-1]))
		}
	}
	if len(forms) == 0 {
		return w
	}
	// A Replacer tries its pairs in order, so the longest goes first: a secret that contains
	// another (a URL and its password) is replaced whole.
	slices.SortFunc(forms, func(a, b string) int { return len(b) - len(a) })
	pairs := make([]string, 0, 2*len(forms))
	for _, f := range forms {
		pairs = append(pairs, f, "[redacted]")
	}
	return &redactor{w: w, r: strings.NewReplacer(pairs...)}
}

type redactor struct {
	w io.Writer
	r *strings.Replacer
}

func (r *redactor) Write(p []byte) (int, error) {
	if _, err := io.WriteString(r.w, r.r.Replace(string(p))); err != nil {
		return 0, err
	}
	return len(p), nil
}
