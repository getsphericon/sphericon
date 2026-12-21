package eebad

import (
	"context"
	"time"
)

type UseCase struct{}

func New() *UseCase { return &UseCase{} }

type Broken struct{}

func NewBroken() (*Broken, error) { return &Broken{}, nil } // want `rule 5: NewBroken returns something other than \*Broken alone`

func Prune(context.Context) error { return nil } // want `rule 5: Prune is an exported function of a use case package`

// Detector is a service type beside UseCase.
type Detector struct{}

func (*Detector) Run(context.Context) error { return nil } // want `rule 5: Run is a method of Detector, an exported type with no role constructor`

// Summary is a value type: its methods take no context.
type Summary struct{ N int }

func (s Summary) Total() int { return s.N }

func (u *UseCase) WithClock(func() time.Time) *UseCase { return u } // want `rule 5: WithClock returns \*UseCase`

type Recorder struct{}

func NewRecorder() *Recorder { return &Recorder{} }

func (*Recorder) Tuple() (int, int, error) { return 0, 0, nil } // want `rule 5: Tuple returns 3 values`

func (*Recorder) At(_ context.Context, now time.Time) error { return nil } // want `rule 5: At takes now`

func (*Recorder) Three(context.Context, int, int, int) error { return nil } // want `rule 5: Three takes 3 arguments after ctx and the scope`

func (r *Recorder) WithClock(func() time.Time) *Recorder { return r } // want `rule 5: WithClock returns \*Recorder, a builder`
