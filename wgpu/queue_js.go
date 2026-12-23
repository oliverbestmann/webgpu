//go:build js

package wgpu

import (
	"syscall/js"

	"github.com/oliverbestmann/webgpu/jsx"
)

// Submit as described:
// https://gpuweb.github.io/gpuweb/#dom-gpuqueue-submit
func (g *Queue) Submit(commandBuffers ...*CommandBuffer) SubmissionIndex {
	g.jsValue.Call("submit", sliceToJS(commandBuffers, pointerToJS[CommandBuffer]))
	return SubmissionIndex(0)
}

// OnSubmittedWorkDone as described:
// https://gpuweb.github.io/gpuweb/#dom-gpuqueue-onsubmittedworkdone
//
// It returns before the work is done, as on native.
func (g *Queue) OnSubmittedWorkDone(callback QueueWorkDoneCallback) {
	promise := g.jsValue.Call("onSubmittedWorkDone")

	go func() {
		if _, ok := jsx.Await(promise); !ok {
			callback(QueueWorkDoneStatusError)
			return
		}

		callback(QueueWorkDoneStatusSuccess)
	}()
}

// GetTimestampPeriod always returns 1: browsers resolve timestamp queries in
// nanoseconds, so no conversion is needed.
func (g *Queue) GetTimestampPeriod() float32 {
	return 1
}

// bytesToJS copies the given bytes into a new JavaScript Uint8Array.
func bytesToJS(data []byte) js.Value {
	array := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(array, data)
	return array
}
