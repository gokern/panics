package panics_test

import (
	"errors"
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gokern/panics"
)

const secret = "SECRET-token-4711"

type userRuntimeError struct{}

func (userRuntimeError) Error() string { return secret }

func (userRuntimeError) RuntimeError() {}

func recoverPanic(t *testing.T, value any) *panics.Panic {
	t.Helper()

	err := panics.Catch(func() { panic(value) })

	p, ok := panics.As(err)
	require.True(t, ok)

	return p
}

func TestDescribe_ErrorCarriesTheTypeNeverTheValue(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		value any
		want  string
	}{
		"string": {value: secret, want: "panic: string"},
		"error": {
			value: errors.New(secret),
			want:  "panic: *errors.errorString",
		},
		"wrapped error": {
			value: fmt.Errorf("ctx: %w", errors.New(secret)),
			want:  "panic: *fmt.wrapError",
		},
		"struct": {
			value: struct{ Token string }{Token: secret},
			want:  "panic: struct { Token string }",
		},
		"user type implementing runtime.Error": {
			value: userRuntimeError{},
			want:  "panic: panics_test.userRuntimeError",
		},
	}

	for name, tcase := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := panics.Describe(recoverPanic(t, tcase.value))

			require.Equal(t, tcase.want, err.Error())
			require.NotContains(t, err.Error(), secret)
		})
	}
}

func TestDescribe_RuntimeErrorKeepsTheRuntimeText(t *testing.T) {
	t.Parallel()

	idx := 5

	p, ok := panics.As(panics.Catch(func() { _ = []int{1, 2, 3}[idx] }))
	require.True(t, ok)

	_, isRuntime := p.Value.(runtime.Error)
	require.True(t, isRuntime)

	require.Equal(
		t,
		"panic: runtime.boundsError: runtime error: index out of range [5] with length 3",
		panics.Describe(p).Error(),
	)
}

func TestDescribe_ChainReachesErrPanicOnly(t *testing.T) {
	t.Parallel()

	cause := errors.New(secret)
	err := panics.Describe(recoverPanic(t, cause))

	require.ErrorIs(t, err, panics.ErrPanic)
	require.NotErrorIs(t, err, cause)

	_, ok := panics.As(err)
	require.False(t, ok, "Describe must not expose the *Panic and so its Value")
}

func TestDescribe_StackTraceIsThePanicsOwnFrames(t *testing.T) {
	t.Parallel()

	p := recoverPanic(t, secret)
	err := panics.Describe(p)

	var tracer interface{ StackTrace() []uintptr }

	require.ErrorAs(t, err, &tracer)
	require.Equal(t, p.StackTrace(), tracer.StackTrace())
	require.NotEmpty(t, tracer.StackTrace())

	frames := runtime.CallersFrames(tracer.StackTrace())
	frame, _ := frames.Next()
	require.Contains(t, frame.Function, "recoverPanic")

	tracer.StackTrace()[0] = 0
	require.NotEqual(t, uintptr(0), tracer.StackTrace()[0], "StackTrace returns a copy")
}

func TestDescribe_NilPanic(t *testing.T) {
	t.Parallel()

	err := panics.Describe(nil)

	require.EqualError(t, err, "panic: <nil>")
	require.ErrorIs(t, err, panics.ErrPanic)
}

func TestDescribe_RuntimeErrorFromAnUnhashableMapKey(t *testing.T) {
	t.Parallel()

	var key any = []int{1}

	p, ok := panics.As(panics.Catch(func() { _ = map[any]int{key: 1} }))
	require.True(t, ok)

	require.Equal(
		t,
		"panic: "+fmt.Sprintf("%T", p.Value)+": runtime error: hash of unhashable type []int",
		panics.Describe(p).Error(),
	)
}
