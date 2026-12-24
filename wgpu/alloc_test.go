//go:build !js && !race

// With the race detector sync.Pool drops random objects.

package wgpu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSubmitDoesNotAllocate(t *testing.T) {
	device, queue := newTestDevice(t)
	_, target := newTestTarget(t, device)

	require.Zero(t, testing.AllocsPerRun(200, func() {
		submitPasses(device, queue, target)
	}))

	require.Zero(t, testing.AllocsPerRun(200, func() {
		if err := trySubmitPasses(device, queue, target); err != nil {
			panic(err)
		}
	}))
}

func TestCreateViewDoesNotAllocate(t *testing.T) {
	device, _ := newTestDevice(t)
	texture, _ := newTestTarget(t, device)

	require.Zero(t, testing.AllocsPerRun(200, func() {
		texture.CreateView(nil).Release()
	}))

	require.Zero(t, testing.AllocsPerRun(200, func() {
		view, err := texture.TryCreateView(nil)
		if err != nil {
			panic(err)
		}
		view.Release()
	}))
}

// submitPasses runs a full frame without storing the command objects anywhere.
//
//go:noinline
func submitPasses(device *Device, queue *Queue, target *RenderPassDescriptor) {
	encoder := device.CreateCommandEncoder(nil)
	encoder.BeginRenderPass(target).End()
	encoder.BeginComputePass(nil).End()
	queue.Submit(encoder.Finish(nil))
}

//go:noinline
func trySubmitPasses(device *Device, queue *Queue, target *RenderPassDescriptor) error {
	encoder, err := device.TryCreateCommandEncoder(nil)
	if err != nil {
		return err
	}

	pass, err := encoder.TryBeginRenderPass(target)
	if err != nil {
		return err
	}
	if err := pass.TryEnd(); err != nil {
		return err
	}

	commands, err := encoder.TryFinish(nil)
	if err != nil {
		return err
	}

	queue.Submit(commands)
	return nil
}
