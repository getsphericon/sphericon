package ee_test

import (
	"crypto/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee"
	"github.com/getsphericon/sphericon/ee/domain/insights/analyticsclient"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// staffSessions are the sessions of a Staff sign-in that is on.
func staffSessions(t *testing.T) *staffmembers.Sessions {
	t.Helper()
	return staffmembers.NewSessions(nil, staffmembers.Config{Clock: time.Now, Secret: rand.Text() + rand.Text(), SessionTTL: time.Hour, Attempts: throttle.NewAttempts(nil, time.Now)})
}

func TestTheStaffLicenseNeedsTheStaffSignIn(t *testing.T) {
	_, err := ee.New(ee.Deps{License: testhelper.License(t, licensekey.FeatureStaff)}, workspaceoversight.Config{Clock: time.Now})

	require.ErrorContains(t, err, "SPHERICON_STAFF_JWT_SECRET is required", "the Enterprise sections take the Staff member's sessions")
}

func TestOnlyTheStaffLicenseServesTheEnterpriseSections(t *testing.T) {
	plain, err := ee.New(ee.Deps{License: testhelper.License(t, licensekey.FeatureAudit), StaffSessions: staffSessions(t)}, workspaceoversight.Config{Clock: time.Now})
	require.NoError(t, err)
	off, err := ee.New(ee.Deps{License: testhelper.License(t, licensekey.FeatureAudit)}, workspaceoversight.Config{Clock: time.Now})
	require.NoError(t, err, "an instance without the staff license needs no Staff sign-in")
	licensed, err := ee.New(ee.Deps{License: testhelper.License(t, licensekey.FeatureStaff), StaffSessions: staffSessions(t)}, workspaceoversight.Config{Clock: time.Now})
	require.NoError(t, err)

	assert.Nil(t, plain.StaffSections())
	assert.Nil(t, off.StaffSections())
	assert.NotNil(t, licensed.StaffSections())
}

func TestTheEventSetsAreTheStoreOnlyWhenLicensedAndConfigured(t *testing.T) {
	cfg := analyticsclient.Config{URL: "http://analytics-store:8090", Token: "t", Lag: time.Minute, Timeout: time.Second}
	build := func(l *licensekey.License, c analyticsclient.Config) condition.EventSets {
		e, err := ee.New(ee.Deps{License: l, AnalyticsStore: c}, workspaceoversight.Config{Clock: time.Now})
		require.NoError(t, err)
		return e.EventSets()
	}
	unlicensed := build(testhelper.License(t, licensekey.FeatureAudit), cfg)
	unconfigured := build(testhelper.License(t, licensekey.FeatureAnalyticsStore), analyticsclient.Config{})
	filled := build(testhelper.License(t, licensekey.FeatureAnalyticsStore), cfg)

	assert.Equal(t, condition.CoreSets, unlicensed)
	assert.Equal(t, condition.CoreSets, unconfigured)
	assert.IsType(t, &analyticsclient.Client{}, filled)
}
