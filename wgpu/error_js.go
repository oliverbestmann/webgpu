package wgpu

import (
	"errors"
	"fmt"
	"runtime"
)

func handleJsException(err *error) {
	r := recover()
	if r == nil {
		return
	}

	// get the callers.
	//  skip: this method, panic, js.Value.Call
	var callers [3]uintptr
	runtime.Callers(4, callers[:])
	context := exportedCaller(callers[:])

	switch r := r.(type) {
	case error:
		*err = wrap(r, context)

	case fmt.Stringer:
		*err = Error{
			Context: context,
			Wrapped: errors.New(r.String()),
		}

	default:
		*err = Error{
			Context: context,
			Wrapped: fmt.Errorf("%v", r),
		}
	}
}
