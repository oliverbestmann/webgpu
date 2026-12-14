//go:build !js

package wgpu

// #include "gen_wgpu_wrappers.h"
import "C"
import "errors"

// Caller-owned command objects.
//
// CreateCommandEncoder, BeginComputePass and Finish wrap each object in a new heap
// value with a finalizer, so a program submitting work in a loop allocates three values
// per submission. The Into variants fill a wrapper the caller owns instead: they
// allocate nothing and set no finalizer. Release such a wrapper with Drop, never with
// Release, which clears a finalizer and panics for a wrapper inside a larger value.
// A dropped wrapper can be filled again.

// TryCreateCommandEncoderInto creates a command encoder in enc, which must not hold one.
func (g *Device) TryCreateCommandEncoderInto(enc *CommandEncoder, descriptor *CommandEncoderDescriptor) error {
	if enc.ref != nil {
		return errors.New("wgpu: CommandEncoder in use")
	}
	var desc C.WGPUCommandEncoderDescriptor
	if descriptor != nil && descriptor.Label != "" {
		label := stringViewOf(descriptor.Label)
		defer label.Release()
		desc.label = label.ToC()
	}
	errh := acquireErrorCallback()
	defer errh.Done()
	ref := C.go_wgpuDeviceCreateCommandEncoder(g.ref, errh.ToPointer(), g.ref, &desc)
	if err := errh.ToError(); err != nil {
		C.wgpuCommandEncoderRelease(ref)
		return err
	}
	*enc = CommandEncoder{device: g.addRef(), ref: ref}
	return nil
}

// BeginComputePassInto begins a compute pass in pass, which must not hold one.
func (p *CommandEncoder) BeginComputePassInto(pass *ComputePassEncoder, descriptor *ComputePassDescriptor) error {
	if pass.ref != nil {
		return errors.New("wgpu: ComputePassEncoder in use")
	}
	var desc C.WGPUComputePassDescriptor
	if descriptor != nil {
		label := stringViewOf(descriptor.Label)
		defer label.Release()
		desc.label = label.ToC()
		timestampWrites, release := cPassTimestampWrites(descriptor.TimestampWrites)
		defer release()
		desc.timestampWrites = timestampWrites
	}
	ref := C.wgpuCommandEncoderBeginComputePass(p.ref, &desc)
	if ref == nil {
		return errors.New("wgpu: failed to acquire ComputePassEncoder")
	}
	C.wgpuDeviceAddRef(p.device)
	*pass = ComputePassEncoder{device: p.device, ref: ref}
	return nil
}

// TryFinishInto finishes the encoder into cmd, which must not hold a command buffer.
func (p *CommandEncoder) TryFinishInto(cmd *CommandBuffer, descriptor *CommandBufferDescriptor) error {
	if cmd.ref != nil {
		return errors.New("wgpu: CommandBuffer in use")
	}
	var desc *C.WGPUCommandBufferDescriptor
	if descriptor != nil && descriptor.Label != "" {
		label := C.CString(descriptor.Label)
		defer free(label)
		desc = &C.WGPUCommandBufferDescriptor{label: C.WGPUStringView{data: label, length: C.WGPU_STRLEN}}
	}
	errh := acquireErrorCallback()
	defer errh.Done()
	ref := C.go_wgpuCommandEncoderFinish(p.device, errh.errStr, p.ref, desc)
	if err := errh.ToError(); err != nil {
		C.wgpuCommandBufferRelease(ref)
		return err
	}
	*cmd = CommandBuffer{ref: ref}
	return nil
}

// Drop releases an encoder filled by TryCreateCommandEncoderInto.
func (g *CommandEncoder) Drop() { g.release() }

// Drop releases a pass filled by BeginComputePassInto.
func (g *ComputePassEncoder) Drop() { g.release() }

// Drop releases a command buffer filled by TryFinishInto.
func (g *CommandBuffer) Drop() { g.release() }
