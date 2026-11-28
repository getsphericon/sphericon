package applink_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
)

func TestPageLinkOnAnOrigin(t *testing.T) {
	app := origin.Origin("https://app.example")

	reset := applink.ResetPassword.Link().With(url.Values{"token": {"a b&c"}}).On(app)
	invitation := applink.Invitation.Link("x/y?z").On(app)
	home := applink.Home.Link().On(app)

	assert.Equal(t, "https://app.example/reset-password?token=a+b%26c", reset)
	assert.Equal(t, "https://app.example/invitations/x%2Fy%3Fz", invitation)
	assert.Equal(t, "https://app.example/", home)
}

func TestRelativeLink(t *testing.T) {
	login := applink.Login.Link().With(url.Values{"error": {"denied"}}).String()
	invitation := applink.Invitation.Link("tok").String()

	assert.Equal(t, "/login?error=denied", login)
	assert.Equal(t, "/invitations/tok", invitation)
}

func TestPathLink(t *testing.T) {
	hook := applink.At("/hooks/", "key-1").On(origin.Origin("http://127.0.0.1:8080"))
	bare := applink.At("/hooks/", "key-1").On("")

	assert.Equal(t, "http://127.0.0.1:8080/hooks/key-1", hook)
	assert.Equal(t, "/hooks/key-1", bare, "no origin builds a path without a host")
}
