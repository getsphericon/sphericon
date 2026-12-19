package sessions_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
)

var at = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestOnlySecondFactorAndPasskeySessionsAreStrong(t *testing.T) {
	assert.False(t, sessions.Password().Method.Strong())
	assert.False(t, sessions.Provider(at).Method.Strong())
	assert.False(t, sessions.Email().Method.Strong())
	assert.True(t, sessions.SecondFactor(time.Time{}).Method.Strong())
	assert.True(t, sessions.Passkey(at).Method.Strong())
}

func TestSessionFallsBackToTheWeakestMethodItBeganWith(t *testing.T) {
	assert.Equal(t, sessions.MethodPassword, sessions.SecondFactor(time.Time{}).WithoutSecondFactor().Method)
	assert.Equal(t, sessions.Provider(at), sessions.SecondFactor(at).WithoutSecondFactor().WithProviderLogin(at))
	assert.Equal(t, sessions.MethodProvider, sessions.SecondFactor(at).WithoutSecondFactor().Method)

	gone := sessions.Passkey(at).WithoutPasskeys()
	assert.Equal(t, sessions.MethodPassword, gone.Method)
	assert.True(t, gone.PasskeyCheckAt.IsZero())

	assert.Equal(t, sessions.Passkey(at), sessions.Passkey(at).WithoutSecondFactor())
	assert.Equal(t, sessions.Password(), sessions.Password().WithoutPasskeys())
}

func TestTokenEpochMustEqualTheUsers(t *testing.T) {
	u := &ent.User{SessionEpoch: 3}
	assert.True(t, sessions.Current(u, sessions.Epoch(u)))
	assert.False(t, sessions.Current(u, 2))
}
