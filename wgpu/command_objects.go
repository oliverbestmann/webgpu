package wgpu

// The constructors in this file are called several times per frame. The compiler inlines
// them because they only allocate the object and leave the work to an init method, so the
// object stays on the stack of the caller unless the caller stores it somewhere.
// The tests in alloc_test.go fail if one of them gets too big for that, except for the
// surface texture, which needs a window.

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

// TryCreateView as described:
// https://gpuweb.github.io/gpuweb/#dom-gputexture-createview
func (g *Texture) TryCreateView(descriptor *TextureViewDescriptor) (*TextureView, error) {
	view := new(TextureView)
	if err := g.initView(view, descriptor); err != nil {
		return nil, err
	}
	return view, nil
}

// CreateView is like TryCreateView, but panics on errors.
func (g *Texture) CreateView(descriptor *TextureViewDescriptor) *TextureView {
	view := new(TextureView)
	g.mustInitView(view, descriptor)
	return view
}

//go:noinline
func (g *Texture) mustInitView(view *TextureView, descriptor *TextureViewDescriptor) {
	panicIf(g.initView(view, descriptor), "Texture.CreateView failed")
}

// The caller owns the returned texture and must call [Texture.Release] on it
// after [Surface.Present] and before acquiring the next texture, or when abandoning
// the frame. Releasing it before Present, or after the next acquire, discards the
// current frame.
//
// Unlike other objects, the texture is not released by the garbage collector, as
// that could happen at any time. A [TextureView] does not keep its texture reachable,
// so code that keeps only the view would lose the frame if the texture got collected
// before Present.
//
// You need to check the status of the returned texture, or use SurfaceTexture.Get.
func (g *Surface) TryGetCurrentTexture() (current SurfaceTexture, err error) {
	current.Texture = new(Texture)
	if err = g.initCurrentTexture(&current); err != nil {
		current.Texture = nil
	}
	return
}

// GetCurrentTexture is like TryGetCurrentTexture, but panics on errors.
func (g *Surface) GetCurrentTexture() SurfaceTexture {
	current := SurfaceTexture{Texture: new(Texture)}
	g.mustInitCurrentTexture(&current)
	return current
}

//go:noinline
func (g *Surface) mustInitCurrentTexture(current *SurfaceTexture) {
	panicIf(g.initCurrentTexture(current), "Surface.GetCurrentTexture failed")
}
