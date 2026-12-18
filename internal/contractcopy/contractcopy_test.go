package contractcopy_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/contractcopy"
)

func TestCheckFlagsEveryCopyAndUndeclaredFixtureScope(t *testing.T) {
	findings, err := contractcopy.Check("testdata/bad", "openapi")
	require.NoError(t, err)
	locations := lo.Map(findings, func(f string, _ int) string { return filepath.Base(strings.SplitN(f, ": ", 2)[0]) })
	require.Equal(t, []string{
		"a.go:3", "a.go:7", "b.ts:1", "b.ts:2", "b.ts:3", "c.ts:1", "c.ts:6", "c.ts:10", "c.ts:11", "c.ts:12",
		"d.ts:1", "d.ts:4", "e.ts:1", "e.ts:2", "e.ts:3", "t.yml:1",
	}, locations)
	require.Contains(t, findings[0], "a.go:3")
	require.Contains(t, findings[1], "a.go:7")
	require.Contains(t, findings[2], "b.ts:1")
	require.Contains(t, findings[3], "b.ts:2")
	require.Contains(t, findings[4], "b.ts:3")
	require.Contains(t, findings[5], "c.ts:1")
	require.Contains(t, findings[5], "repeat a TypeSpec enum")
	require.Contains(t, findings[6], "c.ts:6")
	require.Contains(t, findings[6], "the fields of Button")
	require.Contains(t, findings[7], "c.ts:10")
	require.Contains(t, findings[7], "the fields of Button")
	require.Contains(t, findings[8], "c.ts:11")
	require.Contains(t, findings[8], "pageSize = 250")
	require.Contains(t, findings[9], "c.ts:12")
	require.Contains(t, findings[9], "pageSize = 250")
	require.Contains(t, findings[10], "d.ts:1")
	require.Contains(t, findings[10], "string constants repeat a TypeSpec enum")
	require.Contains(t, findings[11], "d.ts:4")
	require.Contains(t, findings[11], "repeats a TypeSpec enum")
	require.Contains(t, findings[12], "e.ts:1")
	require.Contains(t, findings[12], "an opt-out gives no reason")
	require.Contains(t, findings[13], "e.ts:2")
	require.Contains(t, findings[13], "MIN_NAME = 137")
	require.Contains(t, findings[14], "e.ts:3")
	require.Contains(t, findings[14], "an opt-out silences nothing")
	require.Contains(t, findings[15], "t.yml:1")
	require.Contains(t, findings[15], "contacts:erase")
	require.Regexp(t, `rule 6: .*; fix: generate it from TypeSpec$`, findings[0])
}

// A Go bound is not read: the contract's bounds are generated into Go, and the owners use them. A
// value that only equals a limit passes on the line its opt-out names.
func TestCheckPassesUnrelatedValuesAndGoBounds(t *testing.T) {
	findings, err := contractcopy.Check("testdata/clean", "openapi")
	require.NoError(t, err)
	require.Empty(t, findings)
}

// An untrusted image field of a contract the console renders is held back by the click-to-load
// rule (rule 20) under its name, in every one of the rule's lists, or named Member-written in it.
// Here: coverImage is an image by its name and on no list, logo, an ImageUrl, is on one list of
// two, and banner is an ImageUrl that may be null, as OpenAPI 3.2 writes it (an anyOf with null).
func TestCheckImagesFlagsAnUntrustedImageTheRuleMisses(t *testing.T) {
	findings, err := contractcopy.CheckImages("testdata/images/bad", "openapi")
	require.NoError(t, err)
	fields := lo.Map(findings, func(f string, _ int) string { return strings.SplitN(f, ": rule ", 2)[0] })
	require.Equal(t, []string{"site.openapi.json: Contact.banner", "site.openapi.json: Contact.coverImage", "site.openapi.json: Contact.logo"}, fields)

	require.Contains(t, findings[0], "rule 20: ")
}

// An image field the rule holds, one it names Member-written and an untrusted field that is no
// image pass; so does an image field nobody marks untrusted.
func TestCheckImagesPassesTheFieldsTheRuleAccountsFor(t *testing.T) {
	findings, err := contractcopy.CheckImages("testdata/images/clean", "openapi")
	require.NoError(t, err)
	require.Empty(t, findings)
}

// The repository's own contracts and rule agree.
func TestTheClickToLoadRuleHoldsEveryUntrustedImageOfTheConsole(t *testing.T) {
	findings, err := contractcopy.CheckImages("../..", "openapi")
	require.NoError(t, err)
	require.Empty(t, findings)
}

// A TypeSpec enum that lists every member of another enum, in any order, with the same explicit
// values, is a copy the spread (`...Other`) replaces. The finding is on the later declaration.
func TestCheckTypeSpecFlagsAnEnumThatRepeatsAnother(t *testing.T) {
	findings, err := contractcopy.CheckTypeSpec("testdata/tsp/bad")
	require.NoError(t, err)
	locations := lo.Map(findings, func(f string, _ int) string { return strings.SplitN(f, ": ", 2)[0] })
	require.Equal(t, []string{"typespec/a.tsp:12", "typespec/a.tsp:21"}, locations)
	require.Contains(t, findings[0], "a.tsp:12")
	require.Contains(t, findings[0], "enum CopyWithExtra repeats every member of Reason")
	require.Contains(t, findings[0], "...Reason")
	require.Contains(t, findings[1], "a.tsp:21")
	require.Contains(t, findings[1], "enum Twin repeats every member of Reason")
	require.Regexp(t, `rule 6: .*; fix: spread it \(\.\.\.Reason\)$`, findings[0])
}

// A spread, a partial overlap, other explicit values, a copy of fewer than four members and a commented enum pass.
func TestCheckTypeSpecPassesSpreadsAndPartialOverlaps(t *testing.T) {
	findings, err := contractcopy.CheckTypeSpec("testdata/tsp/clean")
	require.NoError(t, err)
	require.Empty(t, findings)
}

// The repository's own TypeSpec holds no such copy.
func TestTheTypeSpecOfTheRepositoryRepeatsNoEnum(t *testing.T) {
	findings, err := contractcopy.CheckTypeSpec("../..")
	require.NoError(t, err)
	require.Empty(t, findings)
}
