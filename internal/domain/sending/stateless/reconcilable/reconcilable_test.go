package reconcilable_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/reconcilable"
)

// account is an authorized store with an active subscription.
func account() reconcilable.Account {
	return reconcilable.Account{External: "store", Authorized: true, Subscribed: true}
}

func TestWhichAccountsAreReconciled(t *testing.T) {
	cases := map[string]struct {
		change func(*reconcilable.Account)
		reads  bool
	}{
		"an authorized store":         {func(*reconcilable.Account) {}, true},
		"named by the Provider alone": {func(a *reconcilable.Account) { a.External, a.Provider = "", "7" }, true},
		"no identity":                 {func(a *reconcilable.Account) { a.External = "" }, false},
		"paused":                      {func(a *reconcilable.Account) { a.Paused = true }, false},
		"its authorization withdrawn": {func(a *reconcilable.Account) { a.Authorized = false }, false},
		"its subscription not active": {func(a *reconcilable.Account) { a.Subscribed = false }, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			a := account()
			tc.change(&a)
			assert.Equal(t, tc.reads, a.Reads())
		})
	}
}
