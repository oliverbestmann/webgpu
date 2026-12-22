package wgpu

// The constructors in this file are called several times per frame. The compiler inlines
// them because they only allocate the object and leave the work to an init method, so the
// object stays on the stack of the caller unless the caller stores it somewhere.
// TestSubmitDoesNotAllocate fails if one of them gets too big for that.

// TryCreateCommandEncoder as described:
// https://gpuweb.github.io/gpuweb/#dom-gpudevice-createcommandencoder
func (g *Device) TryCreateCommandEncoder(descriptor *CommandEncoderDescriptor) (*CommandEncoder, error) {
	encoder := new(CommandEncoder)
	if err := g.initCommandEncoder(encoder, descriptor); err != nil {
		return nil, err
	}
	return encoder, nil
}

// CreateCommandEncoder is like TryCreateCommandEncoder, but panics on errors.
func (g *Device) CreateCommandEncoder(descriptor *CommandEncoderDescriptor) *CommandEncoder {
	encoder := new(CommandEncoder)
	g.mustInitCommandEncoder(encoder, descriptor)
	return encoder
}

//go:noinline
func (g *Device) mustInitCommandEncoder(encoder *CommandEncoder, descriptor *CommandEncoderDescriptor) {
	panicIf(g.initCommandEncoder(encoder, descriptor), "Device.CreateCommandEncoder failed")
}

// TryBeginRenderPass as described:
// https://gpuweb.github.io/gpuweb/#dom-gpucommandencoder-beginrenderpass
func (g *CommandEncoder) TryBeginRenderPass(descriptor *RenderPassDescriptor) (*RenderPassEncoder, error) {
	pass := new(RenderPassEncoder)
	if err := g.initRenderPass(pass, descriptor); err != nil {
		return nil, err
	}
	return pass, nil
}

// BeginRenderPass is like TryBeginRenderPass, but panics on errors.
func (g *CommandEncoder) BeginRenderPass(descriptor *RenderPassDescriptor) *RenderPassEncoder {
	pass := new(RenderPassEncoder)
	g.mustInitRenderPass(pass, descriptor)
	return pass
}

//go:noinline
func (g *CommandEncoder) mustInitRenderPass(pass *RenderPassEncoder, descriptor *RenderPassDescriptor) {
	panicIf(g.initRenderPass(pass, descriptor), "CommandEncoder.BeginRenderPass failed")
}

// BeginComputePass as described:
// https://gpuweb.github.io/gpuweb/#dom-gpucommandencoder-begincomputepass
func (g *CommandEncoder) BeginComputePass(descriptor *ComputePassDescriptor) *ComputePassEncoder {
	pass := new(ComputePassEncoder)
	g.initComputePass(pass, descriptor)
	return pass
}

// TryFinish as described:
// https://gpuweb.github.io/gpuweb/#dom-gpucommandencoder-finish
//
// It also releases the encoder, even if it returns an error.
func (g *CommandEncoder) TryFinish(descriptor *CommandBufferDescriptor) (*CommandBuffer, error) {
	commands := new(CommandBuffer)
	if err := g.initCommandBuffer(commands, descriptor); err != nil {
		return nil, err
	}
	return commands, nil
}

// Finish is like TryFinish, but panics on errors.
func (g *CommandEncoder) Finish(descriptor *CommandBufferDescriptor) *CommandBuffer {
	commands := new(CommandBuffer)
	g.mustInitCommandBuffer(commands, descriptor)
	return commands
}

//go:noinline
func (g *CommandEncoder) mustInitCommandBuffer(commands *CommandBuffer, descriptor *CommandBufferDescriptor) {
	panicIf(g.initCommandBuffer(commands, descriptor), "CommandEncoder.Finish failed")
}
