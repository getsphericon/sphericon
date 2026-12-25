package askedparameters_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/askedparameters"
)

func TestWhichSetsOfParametersAreKept(t *testing.T) {
	set := func(name string) map[string]string { return map[string]string{"queue": name} }
	cases := map[string]struct {
		asked []string
		next  string
		room  int
		kept  []string
	}{
		"the first ask":                 {nil, "a", 3, []string{"a"}},
		"a new set":                     {[]string{"a"}, "b", 3, []string{"a", "b"}},
		"a set listed already":          {[]string{"a", "b"}, "a", 3, []string{"a", "b"}},
		"the oldest after the first go": {[]string{"a", "b", "c"}, "d", 2, []string{"a", "d"}},
		"of two, the newest stays":      {[]string{"a"}, "b", 1, []string{"b"}},
		"one that alone does not fit":   {nil, "a", 0, []string{"a"}},
		"the newest stays without room": {[]string{"a", "b"}, "c", 0, []string{"c"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			asked := lo.Map(tc.asked, func(queue string, _ int) map[string]string { return set(queue) })

			result := askedparameters.With(asked, set(tc.next), func(sets []map[string]string) bool { return len(sets) <= tc.room })

			kept := lo.Map(result, func(values map[string]string, _ int) string { return values["queue"] })
			assert.Equal(t, tc.kept, kept)
		})
	}
}
