// Package typos implements AfterShip email-verifier's mailbox domain suggestion over the
// lists from tools/addresslistgen. The generator uses the same matcher with its freshly read lists.
package typos

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/hbollon/go-edlib"
	"golang.org/x/net/publicsuffix"
)

// maxDomainLength is the longest name DNS carries (RFC 1035), written out with dots. The comparisons
// cost time in proportion to the input, so a longer one is not compared.
const maxDomainLength = 253

// Domains are the library's lists. Free, SecondLevel and TopLevel are sorted. Providers, which a whole
// domain is compared against, keeps the library's order: the biggest first.
type Domains struct {
	Free, Providers, SecondLevel, TopLevel []string
}

// Suggest returns a replacement for a misspelled domain, or the empty string. Of candidates with the
// same score the earlier one wins.
func (d Domains) Suggest(domain string) string {
	if domain == "" || len(domain) > maxDomainLength {
		return ""
	}
	domain = strings.ToLower(domain)
	labels := strings.Split(domain, ".")
	last := len(labels) - 1
	base, top := "", labels[last]
	if last > 0 {
		base = labels[last-1]
	}
	if contains(d.Free, domain) || (contains(d.SecondLevel, base) && contains(d.TopLevel, top)) {
		return ""
	}
	if match := closest(domain, d.Providers, 0.82); match != "" {
		return match
	}
	if match := closest(base, d.SecondLevel, 0.82); match != "" {
		labels[last-1] = match
	}
	// A top-level domain of the public suffix list is real, whether or not TopLevel names it
	// (yahoo.cl). PublicSuffix answers the last label with icann false only when no rule lists it.
	if suffix, icann := publicsuffix.PublicSuffix(domain); base != "" && !icann && suffix == top {
		if match := closest(top, d.TopLevel, 0.6); match != "" {
			labels[last] = match
		}
	}
	if suggested := strings.Join(labels, "."); suggested != domain {
		return suggested
	}
	return ""
}

func contains(sorted []string, domain string) bool {
	_, ok := slices.BinarySearch(sorted, domain)
	return ok
}

// closest is the candidate most similar to domain by optimal string alignment distance, which counts
// two swapped neighbouring letters (gamil) as one edit.
func closest(domain string, candidates []string, threshold float32) string {
	if domain == "" || slices.Contains(candidates, domain) {
		return domain
	}
	var best string
	var highest float32
	length := utf8.RuneCountInString(domain)
	for _, candidate := range candidates {
		candidateLength := utf8.RuneCountInString(candidate)
		// The length difference is a lower bound on the edit distance.
		if float32(min(length, candidateLength))/float32(max(length, candidateLength)) < threshold {
			continue
		}
		score, err := edlib.StringsSimilarity(domain, candidate, edlib.OSADamerauLevenshtein)
		if err != nil {
			continue
		}
		if score >= threshold && score > highest {
			best, highest = candidate, score
		}
	}
	return best
}
