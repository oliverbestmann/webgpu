package wgpu

import (
	"fmt"
	"go/token"
	"runtime"
	"strings"
)

type Error struct {
	Context string
	Wrapped error
}

func (v Error) Error() string {
	if v.Context == "" {
		return v.Wrapped.Error()
	}

	return fmt.Sprintf("%s: %s", v.Context, v.Wrapped.Error())
}

func (v Error) Unwrap() error {
	return v.Wrapped
}

func panicIf(err error, context string) {
	if err != nil {
		panic(wrap(err, context))
	}
}

func wrap(err error, context string) error {
	return Error{
		Context: context,
		Wrapped: err,
	}
}

// exportedCaller returns the name of the innermost exported function in callers, like
// wgpu.(*Device).TryCreateBuffer. This skips the init methods of the constructors.
func exportedCaller(callers []uintptr) string {
	frames := runtime.CallersFrames(callers)
	for {
		frame, more := frames.Next()
		name := frame.Function[strings.LastIndexByte(frame.Function, '.')+1:]
		if !more || token.IsExported(name) {
			// strip github.com/.../ from method name
			return frame.Function[strings.LastIndexByte(frame.Function, '/')+1:]
		}
	}
}
