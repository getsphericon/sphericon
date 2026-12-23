// Package require is the part of testify the weakassert tests call.
package require

type TestingT interface{ Errorf(string, ...any) }

func Greater(t TestingT, e1, e2 any, msgAndArgs ...any)               {}
func GreaterOrEqual(t TestingT, e1, e2 any, msgAndArgs ...any)        {}
func Less(t TestingT, e1, e2 any, msgAndArgs ...any)                  {}
func LessOrEqual(t TestingT, e1, e2 any, msgAndArgs ...any)           {}
func GreaterOrEqualf(t TestingT, e1, e2 any, msg string, a ...any)    {}
func Equal(t TestingT, expected, actual any, msgAndArgs ...any)       {}
func EqualValues(t TestingT, expected, actual any, msgAndArgs ...any) {}
func NotEqual(t TestingT, expected, actual any, msgAndArgs ...any)    {}
func Error(t TestingT, err error, msgAndArgs ...any)                  {}
