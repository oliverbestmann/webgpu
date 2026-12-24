//go:build js

package wgpu

func (g *CommandEncoder) initRenderPass(pass *RenderPassEncoder, descriptor *RenderPassDescriptor) (err error) {
	defer handleJsException(&err)
	pass.jsValue = g.jsValue.Call("beginRenderPass", pointerToJS(descriptor))
	return nil
}

func (g *CommandEncoder) initComputePass(pass *ComputePassEncoder, descriptor *ComputePassDescriptor) {
	pass.jsValue = g.jsValue.Call("beginComputePass", pointerToJS(descriptor))
}

// TryCopyBufferToBuffer as described:
// https://gpuweb.github.io/gpuweb/#dom-gpucommandencoder-copybuffertobuffer
func (g *CommandEncoder) TryCopyBufferToBuffer(source *Buffer, sourceOffset uint64, destination *Buffer, destinationOffset uint64, size uint64) (err error) {
	defer handleJsException(&err)
	g.jsValue.Call("copyBufferToBuffer", pointerToJS(source), sourceOffset, pointerToJS(destination), destinationOffset, size)
	return nil
}

// TryCopyBufferToTexture as described:
// https://gpuweb.github.io/gpuweb/#dom-gpucommandencoder-copybuffertotexture
func (g *CommandEncoder) TryCopyBufferToTexture(source *TexelCopyBufferInfo, destination *TexelCopyTextureInfo, copySize *Extent3D) (err error) {
	defer handleJsException(&err)
	g.jsValue.Call("copyBufferToTexture", pointerToJS(source), pointerToJS(destination), pointerToJS(copySize))
	return nil
}

// TryCopyTextureToBuffer as described:
// https://gpuweb.github.io/gpuweb/#dom-gpucommandencoder-copytexturetobuffer
func (g *CommandEncoder) TryCopyTextureToBuffer(source *TexelCopyTextureInfo, destination *TexelCopyBufferInfo, copySize *Extent3D) (err error) {
	defer handleJsException(&err)
	g.jsValue.Call("copyTextureToBuffer", pointerToJS(source), pointerToJS(destination), pointerToJS(copySize))
	return nil
}

// TryCopyTextureToTexture as described:
// https://gpuweb.github.io/gpuweb/#dom-gpucommandencoder-copytexturetotexture
func (g *CommandEncoder) TryCopyTextureToTexture(source *TexelCopyTextureInfo, destination *TexelCopyTextureInfo, copySize *Extent3D) (err error) {
	defer handleJsException(&err)
	g.jsValue.Call("copyTextureToTexture", pointerToJS(source), pointerToJS(destination), pointerToJS(copySize))
	return nil
}

func (g *CommandEncoder) initCommandBuffer(commands *CommandBuffer, descriptor *CommandBufferDescriptor) (err error) {
	defer handleJsException(&err)
	commands.jsValue = g.jsValue.Call("finish", pointerToJS(descriptor))
	return nil
}

func (g *CommandEncoder) TryClearBuffer(buffer *Buffer, offset uint64, size uint64) (err error) {
	defer handleJsException(&err)
	g.jsValue.Call("clearBuffer", buffer.toJS(), offset, uint64ToJS(size))
	return nil
}

func (g *CommandEncoder) TryInsertDebugMarker(label string) (err error) {
	defer handleJsException(&err)
	g.jsValue.Call("insertDebugMarker", label)
	return nil
}

func (g *CommandEncoder) TryPopDebugGroup() (err error) {
	defer handleJsException(&err)
	g.jsValue.Call("popDebugGroup")
	return nil
}

func (g *CommandEncoder) TryPushDebugGroup(label string) (err error) {
	defer handleJsException(&err)
	g.jsValue.Call("pushDebugGroup", label)
	return nil
}

func (g *CommandEncoder) TryResolveQuerySet(querySet *QuerySet, query uint32, count uint32, destination *Buffer, offset uint64) (err error) {
	defer handleJsException(&err)
	g.jsValue.Call("resolveQuerySet", querySet.toJS(), query, count, destination.toJS(), offset)
	return nil
}
