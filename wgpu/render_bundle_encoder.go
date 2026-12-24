//go:build !js

package wgpu

/*

#include <stdlib.h>
#include <wgpu.h>

*/
import "C"
import (
	"cmp"
	"runtime"
	"unsafe"
)

func (g *RenderBundleEncoder) Draw(vertexCount, instanceCount, firstVertex, firstInstance uint32) {
	C.wgpuRenderBundleEncoderDraw(
		g.use().ref,
		C.uint32_t(vertexCount),
		C.uint32_t(instanceCount),
		C.uint32_t(firstVertex),
		C.uint32_t(firstInstance),
	)
	runtime.KeepAlive(g)
}

func (g *RenderBundleEncoder) DrawIndexed(indexCount uint32, instanceCount uint32, firstIndex uint32, baseVertex int32, firstInstance uint32) {
	C.wgpuRenderBundleEncoderDrawIndexed(
		g.use().ref,
		C.uint32_t(indexCount),
		C.uint32_t(instanceCount),
		C.uint32_t(firstIndex),
		C.int32_t(baseVertex),
		C.uint32_t(firstInstance),
	)
	runtime.KeepAlive(g)
}

func (g *RenderBundleEncoder) DrawIndexedIndirect(indirectBuffer *Buffer, indirectOffset uint64) {
	C.wgpuRenderBundleEncoderDrawIndexedIndirect(
		g.use().ref,
		indirectBuffer.use().ref,
		C.uint64_t(indirectOffset),
	)
	runtime.KeepAlive(g)
	runtime.KeepAlive(indirectBuffer)
}

func (g *RenderBundleEncoder) DrawIndirect(indirectBuffer *Buffer, indirectOffset uint64) {
	C.wgpuRenderBundleEncoderDrawIndirect(
		g.use().ref,
		indirectBuffer.use().ref,
		C.uint64_t(indirectOffset),
	)
	runtime.KeepAlive(g)
	runtime.KeepAlive(indirectBuffer)
}

func (g *RenderBundleEncoder) Finish(descriptor *RenderBundleDescriptor) *RenderBundle {
	defer runtime.KeepAlive(g)

	var desc *C.WGPURenderBundleDescriptor

	if descriptor != nil {
		label := C.CString(descriptor.Label)
		defer free(label)

		desc = &C.WGPURenderBundleDescriptor{
			label: C.WGPUStringView{data: label, length: C.WGPU_STRLEN},
		}
	}

	ref := C.wgpuRenderBundleEncoderFinish(g.use().ref, desc)
	if ref == nil {
		panic("Failed to accquire RenderBundle")
	}
	return newRenderBundle(ref)
}

func (g *RenderBundleEncoder) InsertDebugMarker(markerLabel string) {
	markerLabelStr := C.CString(markerLabel)
	defer free(markerLabelStr)

	C.wgpuRenderBundleEncoderInsertDebugMarker(g.use().ref, C.WGPUStringView{
		data:   markerLabelStr,
		length: C.WGPU_STRLEN,
	})
	runtime.KeepAlive(g)
}

func (g *RenderBundleEncoder) PopDebugGroup() {
	C.wgpuRenderBundleEncoderPopDebugGroup(g.use().ref)
	runtime.KeepAlive(g)
}

func (g *RenderBundleEncoder) PushDebugGroup(groupLabel string) {
	groupLabelStr := C.CString(groupLabel)
	defer free(groupLabelStr)

	C.wgpuRenderBundleEncoderPushDebugGroup(g.use().ref, C.WGPUStringView{
		data:   groupLabelStr,
		length: C.WGPU_STRLEN,
	})
	runtime.KeepAlive(g)
}

func (g *RenderBundleEncoder) SetBindGroup(groupIndex uint32, group *BindGroup, dynamicOffsets []uint32) {
	dynamicOffsetCount := len(dynamicOffsets)
	if dynamicOffsetCount == 0 {
		C.wgpuRenderBundleEncoderSetBindGroup(g.use().ref, C.uint32_t(groupIndex), group.use().ref, 0, nil)
	} else {
		C.wgpuRenderBundleEncoderSetBindGroup(
			g.use().ref, C.uint32_t(groupIndex), group.use().ref,
			C.size_t(dynamicOffsetCount), (*C.uint32_t)(unsafe.Pointer(&dynamicOffsets[0])),
		)
	}
	runtime.KeepAlive(g)
	runtime.KeepAlive(group)
}

// SetIndexBuffer sets the index buffer for the draws that follow.
// The size defaults to the rest of the buffer if it is 0 or WholeSize.
func (g *RenderBundleEncoder) SetIndexBuffer(buffer *Buffer, format IndexFormat, offset uint64, size uint64) {
	C.wgpuRenderBundleEncoderSetIndexBuffer(
		g.use().ref,
		buffer.use().ref,
		C.WGPUIndexFormat(format),
		C.uint64_t(offset),
		C.uint64_t(cmp.Or(size, WholeSize)),
	)
	runtime.KeepAlive(g)
	runtime.KeepAlive(buffer)
}

func (g *RenderBundleEncoder) SetPipeline(pipeline *RenderPipeline) {
	C.wgpuRenderBundleEncoderSetPipeline(g.use().ref, pipeline.use().ref)
	runtime.KeepAlive(g)
	runtime.KeepAlive(pipeline)
}

// SetVertexBuffer sets the vertex buffer of the slot for the draws that follow.
// The size defaults to the rest of the buffer if it is 0 or WholeSize.
func (g *RenderBundleEncoder) SetVertexBuffer(slot uint32, buffer *Buffer, offset uint64, size uint64) {
	C.wgpuRenderBundleEncoderSetVertexBuffer(
		g.use().ref,
		C.uint32_t(slot),
		buffer.use().ref,
		C.uint64_t(offset),
		C.uint64_t(cmp.Or(size, WholeSize)),
	)
	runtime.KeepAlive(g)
	runtime.KeepAlive(buffer)
}
