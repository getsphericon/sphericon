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
		"customers":                  {importrights.Customers, importrights.Rights{Contacts: true}},
		"events":                     {importrights.Events, importrights.Rights{Events: true}},
		"orders":                     {importrights.Orders, importrights.Rights{}},
		"unknown":                    {importrights.Unknown, both},
		"a value of no declared one": {importrights.Kind(99), both},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.takes, importrights.Of(tc.kind))
		})
	}
}
