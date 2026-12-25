package doctor

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	appdb "github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// checkDatabase covers the connection, the schema Major (what `migrate --status` reads) and
// the Postgres major.
func checkDatabase(ctx context.Context, r *Report, in Input) {
	if in.DB == nil {
		detail := "no connection"
		if in.DBErr != nil {
			detail = in.DBErr.Error()
		}
		r.add("database", Fail, "cannot reach the database: "+detail,
			"Check SPHERICON_DATABASE_URL (host, port, user, password, database name) and that Postgres accepts connections from this machine.")
		r.add("postgres version", Fail, "not checked: the database is unreachable", "Fix the database check above first.")
		return
	}

	st, err := appdb.Status(ctx, in.DB)
	if err != nil {
		r.add("database", Fail, "cannot read the schema: "+err.Error(),
			"Check SPHERICON_DATABASE_URL and that the user may read the schema; on a new database run `sphericon migrate`.")
	} else {
		checkSchema(ctx, r, in, st)
	}

	major, err := postgres.ServerMajor(ctx, in.DB)
	if err != nil {
		r.add("postgres version", Fail, "cannot read the server version: "+err.Error(), "Check SPHERICON_DATABASE_URL.")
		return
	}
	switch {
	case major < MinPostgresMajor:
		r.add("postgres version", Fail, fmt.Sprintf("PostgreSQL %d is older than the oldest supported, %d", major, MinPostgresMajor),
			fmt.Sprintf("Upgrade PostgreSQL to a major between %d and %d (see %s).", MinPostgresMajor, MaxTestedPostgresMajor, docslinks.Upgrading))
	case major > MaxTestedPostgresMajor:
		r.add("postgres version", Warn, fmt.Sprintf("PostgreSQL %d is newer than the newest tested, %d", major, MaxTestedPostgresMajor),
			fmt.Sprintf("It will probably work; run on a major between %d and %d to stay on tested ground.", MinPostgresMajor, MaxTestedPostgresMajor))
	default:
		r.add("postgres version", Pass, fmt.Sprintf("PostgreSQL %d (supported: %d to %d)", major, MinPostgresMajor, MaxTestedPostgresMajor), "")
	}
}

func checkSchema(ctx context.Context, r *Report, in Input, st appdb.SchemaStatus) {
	detail := fmt.Sprintf("schema Major %d, this binary Major %d", st.State.Major, st.BinaryMajor)
	guard := appdb.Guard{Build: in.Build, AutoMigrate: in.Config.AutoMigrate}
	if err := guard.Check(ctx, in.DB); err != nil {
		r.add("database", Fail, detail+": "+err.Error(), "Follow the remedy in the message; the guide is "+docslinks.Upgrading+".")
		return
	}
	if len(st.Pending) > 0 && !in.Config.AutoMigrate {
		r.add("database", Warn, fmt.Sprintf("%s; %d migrations pending", detail, len(st.Pending)),
			"Run `sphericon migrate`, or set SPHERICON_DB_AUTO_MIGRATE=true.")
		return
	}
	r.add("database", Pass, detail, "")
}

// checkSystemMail probes the operator's selected catalog Provider.
func checkSystemMail(ctx context.Context, r *Report, in Input) {
	const name = "system mail"
	const fix = "Check SPHERICON_SYSTEM_EMAIL_URL, or SPHERICON_SYSTEM_EMAIL_PROVIDER, SPHERICON_SYSTEM_EMAIL_CREDENTIALS, SPHERICON_SYSTEM_EMAIL_SETTINGS and SPHERICON_SYSTEM_EMAIL_EXECUTOR."
	err := in.ProbeSystemMail(ctx, in.Config)
	if errors.Is(err, messaging.ErrAccountProbeUnsupported) {
		r.add(name, Warn, err.Error(), "Use an explicit Test send to verify delivery.")
		return
	}
	if err != nil {
		r.add(name, Fail, err.Error(), fix)
		return
	}
	if !in.Config.SystemMailConfigured() {
		if in.Config.RequireEmailVerification {
			r.add(name, Fail, "no System sender is configured and email verification needs mail", fix)
			return
		}
		r.add(name, Skip, "no System sender is configured and email verification is off", "")
		return
	}
	r.add(name, Pass, "the Provider confirmed System sender account access", "")
}

// checkAppURL covers SPHERICON_APP_URL and the origins of links and of inbound addresses, when they are
// apart from it: https, and answering. Load already refused a value that is not an origin.
func checkAppURL(ctx context.Context, r *Report, in Input) {
	cfg := in.Config
	checkOrigin(ctx, r, in, "app url", "SPHERICON_APP_URL", cfg.AppURL)
	if cfg.LinkOrigin() != cfg.AppURL {
		checkOrigin(ctx, r, in, "link url", "SPHERICON_LINK_URL", cfg.LinkURL)
		if cfg.SupportEmail == "" {
			r.add("link url abuse contact", Warn, "the root page of "+cfg.LinkURL.String()+" names no address to report abuse to",
				"Set SPHERICON_SUPPORT_EMAIL to an address somebody reads.")
		}
	}
	if cfg.IngestOrigin() != cfg.AppURL {
		checkOrigin(ctx, r, in, "ingest url", "SPHERICON_INGEST_URL", cfg.IngestURL)
	}
}

func checkOrigin(ctx context.Context, r *Report, in Input, name, variable string, u origin.Origin) {
	r.add(name, Pass, u.String(), "")

	switch {
	case u.Secure():
		r.add(name+" https", Pass, "links and cookies use https", "")
	case isLoopback(u.Host()) || in.Config.IsDev:
		r.add(name+" https", Warn, variable+" is http: fine for local use only",
			"Serve the Instance over https and set "+variable+" to the https origin before real use.")
	default:
		r.add(name+" https", Fail, variable+" is http: session cookies are not Secure, and links and callbacks are unencrypted",
			"Put the Instance behind an https reverse proxy and set "+variable+" to the https origin.")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String()+paths.Healthz, http.NoBody)
	if err == nil {
		var resp *http.Response
		if resp, err = in.HTTP.Do(req); err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				err = fmt.Errorf("GET /healthz answered %s", resp.Status)
			}
		}
	}
	if err != nil {
		r.add(name+" reachable", Fail, fmt.Sprintf("%s does not answer: %v", u, err),
			"Check the DNS name, the reverse proxy and the TLS certificate, and that the Instance is running.")
		return
	}
	r.add(name+" reachable", Pass, u.String()+"/healthz answers 200", "")
}

// checkSecrets covers the encryption keyset, whether it is this database's (ADR 0375), and the JWT
// secret.
func checkSecrets(ctx context.Context, r *Report, in Input) {
	cfg := in.Config
	switch cipher, err := secrets.NewCipher(cfg.EncryptionKey); {
	case strings.TrimSpace(cfg.EncryptionKey) == "":
		r.add("encryption key", Fail, "SPHERICON_ENCRYPTION_KEY is not set",
			"Run `sphericon genkey`, set the output as SPHERICON_ENCRYPTION_KEY and back it up: without it stored credentials cannot be read.")
	case err != nil:
		r.add("encryption key", Fail, "SPHERICON_ENCRYPTION_KEY is not a valid keyset: "+err.Error(),
			"Restore the key you generated with `sphericon genkey`; do not edit it by hand.")
	default:
		checkKeyOfDatabase(ctx, r, in, cipher)
	}

	if err := validateJWTSecret(cfg.JWTSecret); err != nil {
		// Development runs on a committed placeholder: a warning there.
		status := Fail
		if cfg.IsDev {
			status = Warn
		}
		r.add("jwt secret", status, err.Error(), "Generate one with `openssl rand -hex 32` and set it as SPHERICON_JWT_SECRET.")
		return
	}
	r.add("jwt secret", Pass, "SPHERICON_JWT_SECRET is present and strong enough", "")
}

// checkKeyOfDatabase covers a valid keyset against the database. Without a readable one it judges the
// keyset alone: the database check names what is wrong with the connection or the schema.
func checkKeyOfDatabase(ctx context.Context, r *Report, in Input, cipher *secrets.Cipher) {
	const name = "encryption key"
	if in.Ent == nil {
		r.add(name, Pass, "the encryption keyset is present and valid; not compared with the database, which is unreachable", "")
		return
	}
	err := instancestates.NewEncryptionKey(in.Ent, cipher).Verify(ctx)
	switch {
	case errors.Is(err, instancestates.ErrEncryptionKeyMismatch):
		r.add(name, Fail, "SPHERICON_ENCRYPTION_KEY is not the key of this database, and the server refuses to start with it",
			"Set the key this Instance ran with before. If it is lost for good, run `sphericon encryption-key adopt` and enter every stored secret again.")
	case err != nil:
		r.add(name, Warn, "the encryption keyset is valid, but was not compared with the database: "+err.Error(), "Fix the database check above first.")
	default:
		r.add(name, Pass, "the encryption keyset is valid and fits the database", "")
	}
}

// checkLicense reports the License key's state the way the server judges it (ADR 0035).
func checkLicense(r *Report, in Input) {
	cfg := in.Config
	if cfg.LicenseKey == "" {
		r.add("license key", Pass, "none: running the free core", "")
		return
	}
	l, err := licensekey.Parse(cfg.LicenseKey, in.LicensePublicKey, in.Now())
	if errors.Is(err, licensekey.ErrInvalid) {
		r.add("license key", Fail, "SPHERICON_LICENSE_KEY is not valid, and the server refuses to start with it: "+err.Error(),
			"Copy the key again from the license email, or unset SPHERICON_LICENSE_KEY to run the core.")
		return
	}
	if err != nil {
		r.add("license key", Fail, err.Error(), "")
		return
	}
	if at, lapsed := l.LapsedAt(); lapsed {
		r.add("license key", Warn, "the license key expired on "+at.UTC().Format("2006-01-02")+": running the free core",
			"Set a renewed key as SPHERICON_LICENSE_KEY.")
		return
	}
	var features []string
	for _, f := range l.Features() {
		features = append(features, string(f))
	}
	r.add("license key", Pass, "valid: "+strings.Join(features, ", "), "")
}

// checkDKIM resolves the DKIM record of every Sending domain of every live Workspace; a deleted
// domain is not kept working (ADR 0099), so it is left out.
func checkDKIM(ctx context.Context, r *Report, in Input) {
	if in.Ent == nil {
		r.add("dkim", Fail, "not checked: the database is unreachable", "Fix the database check above first.")
		return
	}
	domains, err := in.Ent.SendingDomain.Query().
		Where(sendingdomain.DiscardedAtIsNil(), sendingdomain.HasWorkspaceWith(workspaces.Live())).
		Order(ent.Asc(sendingdomain.FieldID)).
		All(ctx)
	if err != nil {
		r.add("dkim", Fail, "cannot list the Sending domains: "+err.Error(), "Fix the database check above first.")
		return
	}
	if len(domains) == 0 {
		r.add("dkim", Skip, "no Sending domains yet", "")
		return
	}
	// A failed lookup is a line of the report, not an error that stops the rest.
	dns := sendingdomains.NewDNS(in.LookupTXT)
	r.gather(len(domains), dkimLookups, func(part *Report, i int) { checkDomainDKIM(ctx, part, dns, domains[i]) })
}

func checkDomainDKIM(ctx context.Context, r *Report, dns *sendingdomains.DNS, d *ent.SendingDomain) {
	name := "dkim " + d.Domain
	host, _ := sendingdomains.DKIMRecord(d.DkimSelector, d.Domain, d.DkimPublicKey)
	ok, err := dns.VerifyDKIM(ctx, d)
	switch {
	case err != nil:
		r.add(name, Fail, "cannot resolve "+host+": "+err.Error(), "Check that this machine can resolve DNS, then run again.")
	case !ok:
		r.add(name, Fail, "no TXT record at "+host+" carries this domain's key",
			"Publish the TXT record shown for the domain under Sending domains in the app, wait for DNS to propagate, then run again.")
	default:
		r.add(name, Pass, "the record at "+host+" matches", "")
	}
}

// checkMailOrigin compares the origins the Instance serves links on with the one the newest sent
// messages carry (ADR 0036): links already in inboxes keep pointing at the old one. A link on the app
// origin still works after SPHERICON_LINK_URL is set (ADR 0362).
func checkMailOrigin(ctx context.Context, r *Report, in Input) {
	const name = "link url in sent mail"
	if in.Ent == nil {
		r.add(name, Fail, "not checked: the database is unreachable", "Fix the database check above first.")
		return
	}
	current := in.Config.LinkOrigin()
	origins, err := in.Ent.OutboundMessage.Query().
		Where(outboundmessage.LinkOriginNotNil(), outboundmessage.DeliveryStateEQ(deliverystate.Sent),
			outboundmessage.HasWorkspaceWith(workspaces.Live())).
		Order(ent.Desc(outboundmessage.FieldID)).
		Limit(recentMail).
		Select(outboundmessage.FieldLinkOrigin).
		Strings(ctx)
	if err != nil {
		r.add(name, Fail, "cannot read recent mail: "+err.Error(), "Fix the database check above first.")
		return
	}
	if len(origins) == 0 {
		r.add(name, Skip, "no sent mail records its origin yet", "")
		return
	}
	var other []string
	stale := 0
	for _, o := range origins {
		if parsed, err := origin.Parse(o); err != nil || (parsed != current && parsed != in.Config.AppURL) {
			stale++
			if !slices.Contains(other, o) {
				other = append(other, o)
			}
		}
	}
	if stale == 0 {
		r.add(name, Pass, fmt.Sprintf("the links of the last %d sent messages work: new ones are on %s", len(origins), current), "")
		return
	}
	r.add(name, Warn, fmt.Sprintf("%d of the last %d sent messages carry links on %s, but the Instance puts them on %s",
		stale, len(origins), strings.Join(other, ", "), current),
		"Links in mail already delivered, and hook addresses given to providers, still point at the old origin: have the reverse proxy go on passing its requests to the Instance (a redirect loses the POST of a callback or a one-click unsubscribe), or restore the setting (SPHERICON_LINK_URL, else SPHERICON_APP_URL; ADR 0036).")
}

func isLoopback(host string) bool {
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// minJWTSecretLength is the shortest SPHERICON_JWT_SECRET the doctor passes (32 characters = 256
// bits when the secret is hex/random, the HS256 key size).
const minJWTSecretLength = 32

// placeholderSecretMarkers are lowercase fragments of documented example and
// development secrets; a secret containing one was copied, not generated.
var placeholderSecretMarkers = []string{"change-me", "changeme", "change-in-production", "dev-secret", "a-strong-secret"}

// validateJWTSecret is the doctor's rule for SPHERICON_JWT_SECRET: present, long enough and not
// a documented placeholder.
func validateJWTSecret(secret string) error {
	if secret == "" {
		return errors.New("SPHERICON_JWT_SECRET is not set")
	}
	if len(secret) < minJWTSecretLength {
		return fmt.Errorf("SPHERICON_JWT_SECRET must be at least %d characters (e.g. `openssl rand -hex 32`)", minJWTSecretLength)
	}
	lower := strings.ToLower(secret)
	for _, m := range placeholderSecretMarkers {
		if strings.Contains(lower, m) {
			return errors.New("SPHERICON_JWT_SECRET looks like a placeholder; generate one with `openssl rand -hex 32`")
		}
	}
	return nil
}
