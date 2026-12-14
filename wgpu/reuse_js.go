//go:build js

package wgpu

// The Into variants of reuse.go, for the browser. They copy the wrappers the browser
// API returns; reuse is a native concern.

// TryCreateCommandEncoderInto creates a command encoder in enc.
func (g *Device) TryCreateCommandEncoderInto(enc *CommandEncoder, descriptor *CommandEncoderDescriptor) error {
	e, err := g.TryCreateCommandEncoder(descriptor)
	if err != nil {
		return err
	}
	*enc = *e
	return nil
}

// BeginComputePassInto begins a compute pass in pass.
func (p *CommandEncoder) BeginComputePassInto(pass *ComputePassEncoder, descriptor *ComputePassDescriptor) error {
	*pass = *p.BeginComputePass(descriptor)
	return nil
}

// TryFinishInto finishes the encoder into cmd.
func (p *CommandEncoder) TryFinishInto(cmd *CommandBuffer, descriptor *CommandBufferDescriptor) error {
	c, err := p.TryFinish(descriptor)
	if err != nil {
		return err
	}
	*cmd = *c
	return nil
}

// Drop releases an encoder filled by TryCreateCommandEncoderInto.
func (g *CommandEncoder) Drop() { *g = CommandEncoder{} }

// Drop releases a pass filled by BeginComputePassInto.
func (g *ComputePassEncoder) Drop() { *g = ComputePassEncoder{} }

// Drop releases a command buffer filled by TryFinishInto.
func (g *CommandBuffer) Drop() { *g = CommandBuffer{} }
