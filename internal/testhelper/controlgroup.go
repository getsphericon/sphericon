package testhelper

import (
	"context"
	"time"
)

// HoldoutSalt draws, at HoldoutShare, a Control group of Acme that holds Alice, Tessa (the
// confirmed texter) and Liam (the Telegram chat) and leaves Carol out: worked out by hand from the
// membership hash, md5 of "<salt>:<contact id>", its first 32 bits mod 10000 under share × 100.
const (
	HoldoutSalt  = "holdout-41783"
	HoldoutShare = 5
)

// OpenControlGroup turns on the Control group of the Workspace ws with a salt of the test's, so the
// test knows who is in it (a period the Workspace's settings open draws a random one).
func (env *TestEnv) OpenControlGroup(ctx context.Context, ws int64, salt string, share int) {
	// test writes: an open period holds back the marketing of every test of its Workspace, so no
	// fixture holds one, and a test that needs one opens it with a salt it knows.
	err := env.DB.Scoped(ws).ControlGroupPeriod().Create().
		SetSalt(salt).SetShare(share).SetStartedAt(time.Now()).Exec(ctx)
	if err != nil {
		panic(err)
	}
}
