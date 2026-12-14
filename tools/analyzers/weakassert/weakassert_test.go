package weakassert_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/getsphericon/sphericon/tools/analyzers/weakassert"
)

func TestWeakassert(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), weakassert.Analyzer, "bad", "clean")
}
