//go:build !js

package wgpu

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const useReleasedEncoder = "wgpu: use of a nil or released CommandEncoder"

func TestUseAfterRelease(t *testing.T) {
	device, queue := newTestDevice(t)

	encoder := device.CreateCommandEncoder(nil)
	require.True(t, encoder.IsValid())

	encoderCopy := *encoder
	encoder.Release()
	require.False(t, encoder.IsValid())
	require.False(t, encoderCopy.IsValid())

	require.PanicsWithValue(t, useReleasedEncoder, func() { encoder.Finish(nil) })
	require.PanicsWithValue(t, useReleasedEncoder, func() { encoderCopy.Finish(nil) })
	require.PanicsWithValue(t, useReleasedEncoder, func() { (*CommandEncoder)(nil).Finish(nil) })
	require.PanicsWithValue(t, useReleasedEncoder, func() { new(CommandEncoder).Finish(nil) })

	// put a new object into the released state, the pool alone would not always do that
	state := encoder.state
	other := device.CreateCommandEncoder(nil)
	ref, deviceRef := other.state.ref, other.state.device
	other.state.ref, other.state.device = nil, nil
	state.ref, state.device = ref, deviceRef
	reused := &CommandEncoder{state: state, generation: state.generation.Load()}

	// the old references must not affect it
	encoder.Release()
	encoderCopy.Release()
	require.False(t, encoder.IsValid())
	require.True(t, reused.IsValid())

	commands := reused.Finish(nil)
	defer commands.Release()
	queue.Submit(commands)
}

func TestConsumedObjectsAreReleased(t *testing.T) {
	device, queue := newTestDevice(t)
	_, target := newTestTarget(t, device)

	encoder := device.CreateCommandEncoder(nil)

	compute := encoder.BeginComputePass(nil)
	compute.End()
	require.PanicsWithValue(t, "wgpu: use of a nil or released ComputePassEncoder", compute.End)

	render := encoder.BeginRenderPass(target)
	render.End()
	require.PanicsWithValue(t, "wgpu: use of a nil or released RenderPassEncoder", render.End)

	commands := encoder.Finish(nil)
	require.PanicsWithValue(t, useReleasedEncoder, func() { encoder.Finish(nil) })

	queue.Submit(commands)
	require.PanicsWithValue(t, "wgpu: use of a nil or released CommandBuffer", func() { queue.Submit(commands) })

	// finishing with an open pass is an error, that also consumes the encoder
	encoder = device.CreateCommandEncoder(nil)
	pass := encoder.BeginComputePass(nil)
	defer pass.Release()

	_, err := encoder.TryFinish(nil)
	require.Error(t, err)
	require.False(t, encoder.IsValid())
}

func TestShareAppliesToAllCopies(t *testing.T) {
	device, _ := newTestDevice(t)

	buffer := device.CreateBuffer(&BufferDescriptor{Size: 64, Usage: BufferUsageVertex})
	bufferCopy := *buffer

	Share(buffer)
	bufferCopy.Release()
	buffer.Release()
	require.True(t, buffer.IsValid())
	require.True(t, bufferCopy.IsValid())

	// sharing a released object must not affect the object that reuses its state
	released := device.CreateBuffer(&BufferDescriptor{Size: 64, Usage: BufferUsageVertex})
	released.Release()
	Share(released)
	require.False(t, released.state.shared)
}

func TestReleaseByGC(t *testing.T) {
	device, _ := newTestDevice(t)

	// wgpu-native does not count the live objects, so the finalizers do it. This replaces
	// the finalizer of the state with one that also counts.
	var released atomic.Int64
	countRelease := func(state *bufferState) {
		runtime.SetFinalizer(state, nil)
		runtime.SetFinalizer(state, func(s *bufferState) {
			s.finalize()
			if s.ref == nil && s.device == nil {
				released.Add(1)
			}
		})
	}

	const count = 50

	var kept []*Buffer
	func() {
		for range count {
			desc := &BufferDescriptor{Size: 64, Usage: BufferUsageVertex}
			countRelease(device.CreateBuffer(desc).state)

			buffer := device.CreateBuffer(desc)
			buffer.state.keepOnGC = true
			kept = append(kept, buffer)
		}
	}()

	require.Eventually(t, func() bool {
		runtime.GC()
		return released.Load() == count
	}, 10*time.Second, 10*time.Millisecond)

	// finalizing does not release an object with keepOnGC, releasing resets the flag
	for _, buffer := range kept {
		state := buffer.state
		state.finalize()
		require.True(t, buffer.IsValid())
		require.NotNil(t, state.ref)

		buffer.Release()
		require.False(t, buffer.IsValid())
		require.Nil(t, state.ref)
		require.False(t, state.keepOnGC)
	}
}
