package senderreading_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/senderreading"
)

func TestReadSaysWhomAnAnswerConcerns(t *testing.T) {
	available := accountcheck.CheckAvailable
	unavailable := accountcheck.CheckUnavailable
	for name, tc := range map[string]struct {
		answer senderreading.Answer
		want   senderreading.Reading
	}{
		"a refused token is the account's": {
			senderreading.Answer{Access: unavailable, Issue: accountcheck.IssueInvalidCredentials},
			senderreading.Reading{Availability: unavailable, Issue: accountcheck.IssueInvalidCredentials, Answered: true, AccountRefused: true},
		},
		"no answer says nothing": {
			senderreading.Answer{Access: accountcheck.CheckUnknown, Issue: accountcheck.IssueTemporarilyUnavailable},
			senderreading.Reading{Availability: accountcheck.CheckUnknown, Issue: accountcheck.IssueTemporarilyUnavailable},
		},
		"a number not connected is refused alone": {
			senderreading.Answer{Access: available, Feature: &senderreading.Feature{Availability: unavailable, Issue: accountcheck.IssueSetupRequired}},
			senderreading.Reading{Availability: unavailable, Issue: accountcheck.IssueSetupRequired, Answered: true, SenderRefused: true},
		},
		"a passing failure of the number refuses nothing": {
			senderreading.Answer{Access: available, Feature: &senderreading.Feature{Availability: unavailable, Issue: accountcheck.IssueTemporarilyUnavailable}},
			senderreading.Reading{Availability: unavailable, Issue: accountcheck.IssueTemporarilyUnavailable, Answered: true},
		},
		"the limits of the number, with no daily one": {
			senderreading.Answer{Access: available, Feature: &senderreading.Feature{Availability: available, Quota: true, PerSecond: 80}},
			senderreading.Reading{Availability: available, Answered: true, Limits: true, PerSecond: new(80)},
		},
		"both limits": {
			senderreading.Answer{Access: available, PerDay: 1000, Feature: &senderreading.Feature{Availability: available, Quota: true}},
			senderreading.Reading{Availability: available, Answered: true, Limits: true, PerDay: new(1000)},
		},
		"nothing of the sending": {
			senderreading.Answer{Access: available},
			senderreading.Reading{Availability: accountcheck.CheckUnknown, Answered: true},
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, senderreading.Read(tc.answer))
		})
	}
}
