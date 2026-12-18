// Package typos implements AfterShip email-verifier's mailbox domain suggestion over the
// lists from tools/addresslistgen. The generator uses the same matcher with its freshly read lists.
package typos

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/hbollon/go-edlib"
)

type Domains struct {
	Free, SecondLevel, TopLevel []string
}

// Suggest returns a replacement for a misspelled domain. The lists are sorted so that
// equal-scoring suggestions, which upstream ties by map iteration order, stay stable.
// Prefer a candidate of the same length when it has the same score.
func (d Domains) Suggest(domain string) string {
	if domain == "" {
		return ""
	}
	domain = strings.ToLower(domain)
	base, top := "", domain
	if last := strings.LastIndex(domain, "."); last >= 0 {
		base, top = domain[:last], domain[last+1:]
		if separator := strings.LastIndex(base, "."); separator >= 0 {
			base = base[separator+1:]
		}
	}
	if contains(d.Free, domain) || (contains(d.SecondLevel, base) && contains(d.TopLevel, top)) {
		return ""
	}
	if match := closest(domain, d.Free, 0.82); match != "" {
		return match
	}
	suggested := domain
	if match := closest(base, d.SecondLevel, 0.82); match != "" && match != base {
		suggested = strings.ReplaceAll(suggested, base, match)
	}
	if match := closest(top, d.TopLevel, 0.6); match != "" && match != top && base != "" {
		suggested = strings.ReplaceAll(suggested, top, match)
	}
	if suggested == domain {
		return ""
	}
	return suggested
}

func contains(domains []string, domain string) bool {
	_, ok := slices.BinarySearch(domains, domain)
	return ok
}

func closest(domain string, candidates []string, threshold float32) string {
	if domain == "" || contains(candidates, domain) {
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
		score, err := edlib.StringsSimilarity(domain, candidate, edlib.Levenshtein)
		if err != nil {
			continue
		}
		if score >= threshold && (score > highest || (score == highest && candidateLength == length && utf8.RuneCountInString(best) != length)) {
			best, highest = candidate, score
		}
	}
	return best
}
