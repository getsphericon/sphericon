package feedstep_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/insights/stateless/feedstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

func TestAfter(t *testing.T) {
	for name, tc := range map[string]struct {
		step        warehousefeedstate.LoadState
		left, whole bool
		want        feedstep.Outcome
	}{
		"the history has more":          {step: warehousefeedstate.LoadFirst, left: true, want: feedstep.Outcome{More: true}},
		"the history is in":             {step: warehousefeedstate.LoadFirst, want: feedstep.Outcome{More: true, Full: true}},
		"names have more":               {step: warehousefeedstate.LoadFirst, left: true, whole: true, want: feedstep.Outcome{More: true}},
		"names are in":                  {step: warehousefeedstate.LoadFirst, whole: true, want: feedstep.Outcome{Full: true}},
		"the changes have more":         {step: warehousefeedstate.LoadFollowing, left: true, want: feedstep.Outcome{More: true}},
		"the changes are in":            {step: warehousefeedstate.LoadFollowing, want: feedstep.Outcome{Full: true}},
		"a new table has every row":     {step: warehousefeedstate.LoadAgain, want: feedstep.Outcome{More: true}},
		"a new table has every removal": {step: warehousefeedstate.LoadClosing, want: feedstep.Outcome{More: true}},
		"a new table was swapped in":    {step: warehousefeedstate.LoadSwapping, want: feedstep.Outcome{More: true, Full: true}},
		"new names were swapped in":     {step: warehousefeedstate.LoadSwapping, whole: true, want: feedstep.Outcome{More: true, Full: true}},
	} {
		assert.Equal(t, tc.want, feedstep.After(tc.step, tc.left, tc.whole), name)
	}
}
