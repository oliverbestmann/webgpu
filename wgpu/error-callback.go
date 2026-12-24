//go:build !js

package wgpu

import (
	"errors"
	"runtime"
)

// #include "gen_wgpu_wrappers.h"
import "C"

var allocErrorCallbackValue = makeTypedPool[errorCallback]()

type errorCallback struct {
	inUse  bool
	errStr *C.char
}

func acquireErrorCallback() *errorCallback {
	cb := allocErrorCallbackValue.Get()

	if cb.inUse {
		// someone else initialized this instance after calling Done()
		// This should never happen.
		panic("errorCallback missuse detected")
	}

	cb.inUse = true

	if cb.errStr == nil {
		cb.errStr = calloc[C.char](int(C.error_buf_size()))

		// if this instance gets cleaned up, we need to release
		// the error memory too
		runtime.AddCleanup(cb, cfree, cb.errStr)
	}

	// clear string by setting the first byte to zero
	*cb.errStr = 0

	return cb
}

func cfree(ch *C.char) {
	free(ch)
}

func (v *errorCallback) Done() {
	if !v.inUse {
		// someone else called done on this instance.
		// This should never happen.
		panic("errorCallback missuse detected")
	}

	v.inUse = false

	// return the instance back to the pool
	allocErrorCallbackValue.Put(v)
}

func (v *errorCallback) ToPointer() *C.char {
	return v.errStr
}

// ToError names the calling method in the error, so it must be called from the method
// that runs the C call.
func (v *errorCallback) ToError() error {
	if *v.errStr == 0 {
		return nil
	}

	var callers [3]uintptr
	runtime.Callers(2, callers[:])

	// convert the message to a string
	message := C.GoString(v.errStr)

	return Error{
		Context: exportedCaller(callers[:]),
		Wrapped: errors.New(message),
	}
}
