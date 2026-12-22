//go:build !js

package wgpu

import (
	"testing"
)

// newTestTarget returns a render target and a render pass descriptor for it.
func newTestTarget(t testing.TB, device *Device) (*Texture, *RenderPassDescriptor) {
	t.Helper()

	texture := device.CreateTexture(&TextureDescriptor{
		Usage:         TextureUsageRenderAttachment,
		Dimension:     TextureDimension2D,
		Size:          Extent3D{Width: 16, Height: 16, DepthOrArrayLayers: 1},
		Format:        TextureFormatRGBA8Unorm,
		MipLevelCount: 1,
		SampleCount:   1,
	})
	t.Cleanup(texture.Release)

	view := texture.CreateView(nil)
	t.Cleanup(view.Release)

	return texture, &RenderPassDescriptor{
		ColorAttachments: []RenderPassColorAttachment{{
			View:    view,
			LoadOp:  LoadOpClear,
			StoreOp: StoreOpStore,
		}},
	}
}

//go:noinline
func encodeComputePass(device *Device) *CommandBuffer {
	encoder := device.CreateCommandEncoder(nil)
	defer encoder.Release()

	pass := encoder.BeginComputePass(nil)
	pass.End()
	pass.Release()

	return encoder.Finish(nil)
}

//go:noinline
func submitRenderPass(device *Device, queue *Queue, target *RenderPassDescriptor) {
	encoder := device.CreateCommandEncoder(nil)
	defer encoder.Release()

	pass := encoder.BeginRenderPass(target)
	pass.End()
	pass.Release()

	commands := encoder.Finish(nil)
	defer commands.Release()

	queue.Submit(commands)
}

// BenchmarkEncode records without submitting, so it has little noise from the driver.
func BenchmarkEncode(b *testing.B) {
	device, _ := newTestDevice(b)

	b.ReportAllocs()
	for b.Loop() {
		encodeComputePass(device).Release()
	}
}

func BenchmarkSubmit(b *testing.B) {
	device, queue := newTestDevice(b)
	_, target := newTestTarget(b, device)

	b.ReportAllocs()
	for b.Loop() {
		submitRenderPass(device, queue, target)
		device.Poll(true, nil)
	}
}

// BenchmarkPassCall measures one of the calls that a frame issues by the thousands.
func BenchmarkPassCall(b *testing.B) {
	device, _ := newTestDevice(b)
	_, target := newTestTarget(b, device)

	buffer := device.CreateBuffer(&BufferDescriptor{Size: 64, Usage: BufferUsageVertex})
	defer buffer.Release()

	encoder := device.CreateCommandEncoder(nil)
	defer encoder.Release()

	pass := encoder.BeginRenderPass(target)
	defer pass.Release()

	b.Run("SetStencilReference", func(b *testing.B) {
		for b.Loop() {
			pass.SetStencilReference(1)
		}
	})

	b.Run("GetSize", func(b *testing.B) {
		for b.Loop() {
			buffer.GetSize()
		}
	})
}

func BenchmarkCreateBuffer(b *testing.B) {
	device, _ := newTestDevice(b)

	b.ReportAllocs()
	for b.Loop() {
		device.CreateBuffer(&BufferDescriptor{Size: 64, Usage: BufferUsageVertex}).Release()
	}
}

// BenchmarkCreateViewNoRelease leaves the views to the garbage collector.
func BenchmarkCreateViewNoRelease(b *testing.B) {
	device, _ := newTestDevice(b)
	texture, _ := newTestTarget(b, device)

	b.ReportAllocs()
	for b.Loop() {
		texture.CreateView(nil)
	}
}
