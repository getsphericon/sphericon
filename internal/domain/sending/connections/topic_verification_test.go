package connections

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// No fixture's schema takes parameters large enough to reach the budget through the APIs.
func TestAskedParametersStayWithinTheBudget(t *testing.T) {
	var asked []map[string]string
	for i := range 6 {
		asked = askedWith(asked, map[string]string{"set": strconv.Itoa(i), "filter": strings.Repeat("x", previousParametersBudget/3)})
	}
	asked = askedWith(asked, asked[len(asked)-1])

	var kept []string
	for _, set := range asked {
		kept = append(kept, set["set"])
	}
	assert.Equal(t, []string{"0", "5"}, kept, "the confirmed set and the newest are kept")
	assert.LessOrEqual(t, previousParametersSize(asked), previousParametersBudget)
}
