// Package assert is the part of testify the weakassert tests call.
package assert

type TestingT interface{ Errorf(string, ...any) }

func Greater(t TestingT, e1, e2 any, msgAndArgs ...any)                {}
func GreaterOrEqual(t TestingT, e1, e2 any, msgAndArgs ...any)         {}
func Less(t TestingT, e1, e2 any, msgAndArgs ...any)                   {}
func LessOrEqual(t TestingT, e1, e2 any, msgAndArgs ...any)            {}
func GreaterOrEqualf(t TestingT, e1, e2 any, msg string, a ...any)     {}
func Equal(t TestingT, expected, actual any, msgAndArgs ...any)        {}
func EqualValues(t TestingT, expected, actual any, msgAndArgs ...any)  {}
func NotEqual(t TestingT, expected, actual any, msgAndArgs ...any)     {}
func Error(t TestingT, err error, msgAndArgs ...any)                   {}
func Errorf(t TestingT, err error, msg string, a ...any)               {}
func ErrorIs(t TestingT, err, target error, msgAndArgs ...any)         {}
func ErrorContains(t TestingT, err error, s string, msgAndArgs ...any) {}
func NoError(t TestingT, err error, msgAndArgs ...any)                 {}
