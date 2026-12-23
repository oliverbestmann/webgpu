package wgpu

import (
	"syscall/js"
	"testing"

	"github.com/oliverbestmann/webgpu/jsx"
)

func TestAsyncCallbacks(t *testing.T) {
	// like in the browser, the promises settle in order, after the current event
	fake := js.Global().Call("eval", `({
		mapAsync: (mode) => new Promise((resolve, reject) => setTimeout(mode === 1 ? resolve : reject, 5)),
		onSubmittedWorkDone: () => new Promise(resolve => setTimeout(resolve, 5)),
	})`)
	fake.Set("queue", fake)

	buffer, queue, device := &Buffer{jsValue: fake}, &Queue{jsValue: fake}, &Device{jsValue: fake}

	var read, write MapAsyncStatus
	var submitted QueueWorkDoneStatus

	frameDone := make(chan struct{})
	frame := js.FuncOf(func(js.Value, []js.Value) any {
		buffer.MapAsync(MapModeRead, 0, 4, func(status MapAsyncStatus) {
			// a callback may block
			jsx.Await(fake.Call("onSubmittedWorkDone"))
			read = status
		})
		buffer.MapAsync(MapModeWrite, 0, 4, func(status MapAsyncStatus) { write = status })
		queue.OnSubmittedWorkDone(func(status QueueWorkDoneStatus) { submitted = status })

		if read != 0 || write != 0 || submitted != 0 {
			t.Error("a callback ran before the js callback returned")
		}

		close(frameDone)
		return nil
	})
	defer frame.Release()

	js.Global().Call("setTimeout", frame, 0)
	<-frameDone

	if !device.Poll(true, nil) {
		t.Error("Poll(true) = false")
	}

	if write != MapAsyncStatusError || submitted != QueueWorkDoneStatusSuccess {
		t.Errorf("after the first Poll: write = %v, submitted = %v", write, submitted)
	}

	// the first callback itself waited for the queue
	device.Poll(true, nil)
	if read != MapAsyncStatusSuccess {
		t.Errorf("after the second Poll: read = %v", read)
	}
}
