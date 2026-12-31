package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Codebasics' Liam first came by an ad of the Spring courses and last by a message.
func TestExternalSegmentsPreviewTestsTheSources(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeContactsRead).SegmentsPreview(t.Context(), &externalapi.PreviewSegmentInput{
		Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[
			{"kind":"source","position":"last","test":{"kind":"text","operator":"eq","value":"message"}},
			{"kind":"sourceDetail","position":"first","detail":"campaignName","test":{"kind":"text","operator":"eq","value":"Spring courses"}}
		]}`)),
	})

	require.NoError(t, err)
	assert.Equal(t, int32(1), res.Count)
}
