package panics

import (
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strings"
)

// described is the error [Describe] returns: a recovered panic with the value
// left out.
type described struct {
	text  string
	stack []uintptr
}

// Describe returns an error that names a recovered panic without carrying its
// value, for the places a value must not travel: an error tracker, a trace, a log
// line. A panic value is whatever the panicking code passed, which can be a
// request body, a credential or a query, and a report that renders it has
// published it.
//
// Error is "panic: " and the dynamic type of the value ("panic: string",
// "panic: *errors.errorString"). A value the runtime itself raised, a
// runtime.Error such as an index out of range or a nil map write, keeps its
// text after the type, because the runtime wrote that text and it describes the
// failed operation, not application data: "panic: runtime.boundsError: runtime
// error: index out of range [5] with length 3". A value of a type that merely
// implements runtime.Error is a user type, and renders as its type like any
// other.
//
// StackTrace returns the panic's own frames, the same ones [Panic.StackTrace]
// does, so an error tracker that reads that method still groups by origin.
//
// Unwrap reaches [ErrPanic] and nothing else: errors.Is(err, ErrPanic) holds,
// errors.As does not reach a [*Panic] and so does not reach Value, and no cause
// the value carries is on the chain. A nil *Panic describes as "panic: <nil>"
// with no frames.
func Describe(p *Panic) error {
	if p == nil {
		return &described{text: "panic: <nil>", stack: nil}
	}

	return &described{text: "panic: " + describeValue(p.Value), stack: slices.Clone(p.stack)}
}

// Error returns the text [Describe] documents.
func (d *described) Error() string { return d.text }

// Unwrap reports [ErrPanic] only.
func (*described) Unwrap() error { return ErrPanic }

// StackTrace returns the panic's frames, innermost first, ready for
// runtime.CallersFrames. The result is a copy.
func (d *described) StackTrace() []uintptr { return slices.Clone(d.stack) }

func describeValue(value any) string {
	if value == nil {
		return "<nil>"
	}

	typeName := fmt.Sprintf("%T", value)

	runtimeErr, ok := value.(runtime.Error)
	if ok && isRuntimeType(value) && !isTypedNil(value) {
		return typeName + ": " + runtimeErr.Error()
	}

	return typeName
}

// isRuntimeType reports whether the value's type is declared by the runtime or
// one of its internal packages (internal/runtime/maps raises some of the
// runtime's own errors), as opposed to a user type that happens to implement
// runtime.Error.
func isRuntimeType(value any) bool {
	typ := reflect.TypeOf(value)
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}

	path := typ.PkgPath()

	return path == "runtime" || strings.HasPrefix(path, "internal/runtime/")
}
