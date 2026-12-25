package testwrites_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/getsphericon/sphericon/tools/analyzers/testwrites"
)

func TestTestwrites(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), testwrites.Analyzer, "bad", "clean", "github.com/getsphericon/sphericon/internal/testhelper",
		"github.com/getsphericon/sphericon/ee/eetest",
		"github.com/getsphericon/sphericon/internal/jobs/modulewrites",
		"github.com/getsphericon/sphericon/internal/domain/contacts/tags", "github.com/getsphericon/sphericon/internal/api/site")
}
