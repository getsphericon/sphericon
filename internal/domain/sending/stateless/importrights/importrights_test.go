package importrights_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/importrights"
)

func TestWhatTheImportOfAStreamTakes(t *testing.T) {
	both := importrights.Rights{Contacts: true, Events: true}
	cases := map[string]struct {
		kind  importrights.Kind
		takes importrights.Rights
	}{
		"a stream of customers":       {importrights.Customers, importrights.Rights{Contacts: true}},
		"a stream of events":          {importrights.Events, importrights.Rights{Events: true}},
		"a stream of orders":          {importrights.Orders, importrights.Rights{}},
		"a stream of an unknown kind": {importrights.Unknown, both},
		"a value of no declared one":  {importrights.Kind(99), both},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.takes, importrights.Of(tc.kind))
		})
	}
}
