// Package privaterelayranges owns the Private relay ranges (GLOSSARY "Private relay range") and
// tells with them and the user-agent an open or click made by software from one made by a person (ADR 0053,
// GLOSSARY: Machine engagement). A hit is machine when its user-agent belongs to a known crawler
// or scanner (the crawler-user-agents list, a maintained library) or its address lies inside an
// iCloud Private Relay egress range, a list Apple publishes and the refresh job keeps in a plain
// table. An open is the one exception among the crawlers: Gmail and Yahoo load a message's images
// through a display proxy of their own to show it, so an open through one is the person's
// (DisplayProxies). Detection is a partial signal: Apple publishes no list for Mail Privacy
// Protection and the Private Relay list is known to be incomplete. Neither the address nor the
// user-agent is kept: they are read for the verdict and dropped.
//
// The table holds no Workspace data, so the package holds the raw ent client.
package privaterelayranges

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gaissmai/bart"
	agents "github.com/monperrus/crawler-user-agents"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/privaterelayrange"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// RangesURL is where Apple publishes the Private Relay egress ranges, one CSV row per range
// (`172.224.224.0/31,GB,GB-LND,London,`).
const RangesURL = "https://mask-api.icloud.com/egress-ip-ranges.csv"

const (
	// reloadAfter is how long the in-memory copy of the table serves before it is read again.
	reloadAfter = time.Hour
	// reloadRetry is how long after a failed read the table is read again.
	reloadRetry = time.Minute
	// insertBatch bounds the rows of one INSERT while the table is replaced.
	insertBatch = 5000
	fetchLimit  = 64 << 20
)

// LockKey is the advisory lock a refresh holds while it replaces the table: two refreshes at once
// (a second backend, or one river rescued after a restart) take turns, since the second would
// otherwise insert the ranges the first has not committed yet and break the unique constraint.
const LockKey = 7_204_005

// ErrNoRanges is a published list that held no range: it never replaces the stored one.
var ErrNoRanges = errors.New("machine: the published list holds no range")

// Source fetches the published Private Relay list. It is the seam a test replaces so that no
// test reaches the network.
type Source interface {
	Fetch(ctx context.Context) (io.ReadCloser, error)
}

// HTTPSource fetches the list from Apple over HTTPS.
type HTTPSource struct {
	url    string
	client *http.Client
}

// FetchTimeout bounds one fetch of the list.
const FetchTimeout = 2 * time.Minute

// NewHTTPSource builds an HTTP source for the published Private Relay ranges.
func NewHTTPSource(url string, client *http.Client) *HTTPSource {
	return &HTTPSource{url: url, client: client}
}

// Fetch implements Source.
func (s *HTTPSource) Fetch(ctx context.Context) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, http.NoBody)
	if err != nil {
		return nil, err
	}
	// The next fetch is a day away: the connection is closed after this one, not kept idle.
	req.Close = true
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("machine: ranges source answered %s", resp.Status)
	}
	return resp.Body, nil
}

// Detector judges a hit and refreshes the ranges it judges by.
type Detector struct {
	client *ent.Client
	source Source
	now    func() time.Time

	// mu guards the table and its moments; reload is held by the one hit that reads the table again,
	// so the others keep serving the last table meanwhile instead of waiting on the read.
	mu       sync.RWMutex
	reload   sync.Mutex
	ranges   *bart.Lite
	loadedAt time.Time
	// retryAt is when a failed read may be tried again.
	retryAt time.Time
}

// New builds the detector over the raw client and the source of the published list; now is the
// Instance clock a loaded list ages by.
func New(client *ent.Client, source Source, now func() time.Time) *Detector {
	return &Detector{client: client, source: source, now: now}
}

// Kind is the sort of hit a verdict is asked for: an open loads the message's images to show it,
// a click follows a link the message carries.
type Kind int

const (
	// AnOpen is a hit that loads the images of the message it names, as a mailbox does to show it.
	AnOpen Kind = iota
	// AClick is a hit that follows a link the message carries.
	AClick
)

// DisplayProxies is the crawler patterns of the mailbox providers' own image proxies: Gmail and
// Yahoo load a message's images through them to show the message, so an open through one is the
// person's (ADR 0053). The rest of each proxy's traffic is still machine (crawlerVerdict).
var DisplayProxies = []string{"GoogleImageProxy", "YahooMailProxy"}

// IsMachineInput is the hit a verdict is asked for: its kind, its user-agent and its client address.
type IsMachineInput struct {
	Kind       Kind
	UserAgent  string
	ClientAddr string
}

// IsMachine reports whether the hit is machine engagement. An unreadable address or an empty
// user-agent says nothing: only a positive match flags a hit, so a person is never discounted on a
// guess.
func (d *Detector) IsMachine(ctx context.Context, in IsMachineInput) bool {
	if in.UserAgent != "" && crawlerVerdict(in.UserAgent, in.Kind) {
		return true
	}
	addr, err := netip.ParseAddr(in.ClientAddr)
	if err != nil {
		return false
	}
	ranges := d.loaded(ctx)
	return ranges != nil && ranges.Lookup(addr.Unmap())
}

// crawlerVerdict reports whether the user-agent makes a hit of this kind machine. An open through a
// mailbox provider's display proxy is the person's: the proxy loads the images of a message the
// provider is showing. A click through one stays machine (Yahoo's proxy also fetches the URLs a
// message carries), and so does a hit that matches any other crawler.
func crawlerVerdict(userAgent string, kind Kind) bool {
	matched := agents.MatchingCrawlers(userAgent)
	if kind == AClick {
		return len(matched) > 0
	}
	for _, index := range matched {
		if !slices.Contains(DisplayProxies, agents.Crawlers[index].Pattern) {
			return true
		}
	}
	return false
}

// loaded is the in-memory copy of the table, read again when it is older than reloadAfter. One hit
// reads it while the others keep serving the last table; only the first read, with no table yet,
// is waited for. A read that fails is logged and keeps serving the last table (nil before the first
// good read), and is tried again after reloadRetry rather than on every hit.
func (d *Detector) loaded(ctx context.Context) *bart.Lite {
	ranges, current := d.current()
	if current {
		return ranges
	}
	if ranges == nil {
		d.reload.Lock()
	} else if !d.reload.TryLock() {
		return ranges
	}
	defer d.reload.Unlock()
	// Another hit may have read it while this one waited.
	if ranges, current = d.current(); current {
		return ranges
	}
	rows, err := d.client.PrivateRelayRange.Query().Select(privaterelayrange.FieldCidr).Strings(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "machine: the Private Relay ranges cannot be read, the last table keeps serving", "err", err)
		d.mu.Lock()
		d.retryAt = d.now().Add(reloadRetry)
		d.mu.Unlock()
		return ranges
	}
	table := new(bart.Lite)
	for _, cidr := range rows {
		if p, err := netip.ParsePrefix(cidr); err == nil {
			table.Insert(p)
		}
	}
	d.mu.Lock()
	d.ranges, d.loadedAt = table, d.now()
	d.mu.Unlock()
	return table
}

// current is the table in memory and whether it serves as it is: read within reloadAfter, or a
// failed read too recent to try again.
func (d *Detector) current() (*bart.Lite, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	now := d.now()
	return d.ranges, (d.ranges != nil && now.Sub(d.loadedAt) < reloadAfter) || now.Before(d.retryAt)
}

// Refresh replaces the stored ranges with the published list. A failure of any kind, a fetch
// error, an unreadable or empty list or a failed write, leaves the old ranges in place.
func (d *Detector) Refresh(ctx context.Context) error {
	body, err := d.source.Fetch(ctx)
	if err != nil {
		return fmt.Errorf("machine: fetch ranges: %w", err)
	}
	defer func() { _ = body.Close() }()
	prefixes, err := parseRanges(io.LimitReader(body, fetchLimit))
	if err != nil {
		return err
	}
	if err := d.replace(ctx, prefixes); err != nil {
		return err
	}
	d.mu.Lock()
	d.loadedAt = time.Time{} // stale: the next hit reads the new table
	d.mu.Unlock()
	return nil
}

// The unique constraint of the Private relay ranges (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault("private_relay_ranges_cidr_key",
		"the published list is read without repeats (parseRanges) and replaces the whole table in one transaction, under LockKey"),
)

func (d *Detector) replace(ctx context.Context, prefixes []netip.Prefix) error {
	tx, err := d.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := postgres.LockTx(ctx, tx, LockKey); err != nil {
		return fmt.Errorf("machine: lock the ranges: %w", err)
	}
	if _, err := tx.PrivateRelayRange.Delete().Exec(ctx); err != nil {
		return err
	}
	for batch := range slices.Chunk(prefixes, insertBatch) {
		builders := make([]*ent.PrivateRelayRangeCreate, len(batch))
		for i, p := range batch {
			builders[i] = tx.PrivateRelayRange.Create().SetCidr(p.String())
		}
		if err := tx.PrivateRelayRange.CreateBulk(builders...).Exec(ctx); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// parseRanges reads the first column of each row as a CIDR range, masked and without
// duplicates. A row that is not a range is skipped; a list with no range at all is an error.
func parseRanges(r io.Reader) ([]netip.Prefix, error) {
	seen := map[netip.Prefix]struct{}{}
	var out []netip.Prefix
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		cidr, _, _ := strings.Cut(strings.TrimSpace(sc.Text()), ",")
		p, err := netip.ParsePrefix(cidr)
		if err != nil {
			continue
		}
		p = p.Masked()
		if _, dup := seen[p]; dup {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("machine: read ranges: %w", err)
	}
	if len(out) == 0 {
		return nil, ErrNoRanges
	}
	return out, nil
}
