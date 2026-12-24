//go:build !js

package wgpu

/*
#include "gen_wgpu_wrappers.h"
*/
import "C"
import (
	"cmp"
	"runtime"
	"unsafe"
)

func (p *RenderPassEncoder) BeginOcclusionQuery(queryIndex uint32) {
	C.wgpuRenderPassEncoderBeginOcclusionQuery(p.use().ref, C.uint32_t(queryIndex))
	runtime.KeepAlive(p)
}

func (p *RenderPassEncoder) BeginPipelineStatisticsQuery(querySet *QuerySet, queryIndex uint32) {
	C.wgpuRenderPassEncoderBeginPipelineStatisticsQuery(p.use().ref, querySet.use().ref, C.uint32_t(queryIndex))
	runtime.KeepAlive(p)
	runtime.KeepAlive(querySet)
}

func (p *RenderPassEncoder) Draw(vertexCount, instanceCount, firstVertex, firstInstance uint32) {
	C.wgpuRenderPassEncoderDraw(p.use().ref,
		C.uint32_t(vertexCount),
		C.uint32_t(instanceCount),
		C.uint32_t(firstVertex),
		C.uint32_t(firstInstance),
	)
	runtime.KeepAlive(p)
}

func (p *RenderPassEncoder) DrawIndexed(indexCount uint32, instanceCount uint32, firstIndex uint32, baseVertex int32, firstInstance uint32) {
	C.wgpuRenderPassEncoderDrawIndexed(p.use().ref,
		C.uint32_t(indexCount),
		C.uint32_t(instanceCount),
		C.uint32_t(firstIndex),
		C.int32_t(baseVertex),
		C.uint32_t(firstInstance),
	)
	runtime.KeepAlive(p)
}

func (p *RenderPassEncoder) DrawIndexedIndirect(indirectBuffer *Buffer, indirectOffset uint64) {
	C.wgpuRenderPassEncoderDrawIndexedIndirect(p.use().ref, indirectBuffer.use().ref, C.uint64_t(indirectOffset))
	runtime.KeepAlive(p)
	runtime.KeepAlive(indirectBuffer)
}

func (p *RenderPassEncoder) DrawIndirect(indirectBuffer *Buffer, indirectOffset uint64) {
	C.wgpuRenderPassEncoderDrawIndirect(p.use().ref, indirectBuffer.use().ref, C.uint64_t(indirectOffset))
	runtime.KeepAlive(p)
	runtime.KeepAlive(indirectBuffer)
}

// TryEnd ends the current render pass encoder.
// This will also release the instance, so it must not be used afterwards
// TryEnd ends the pass and releases it, even if it returns an error.
func (p *RenderPassEncoder) TryEnd() error {
	defer runtime.KeepAlive(p)

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuRenderPassEncoderEnd(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
	)
	p.Release()

	return errh.ToError()
}

func (p *RenderPassEncoder) EndOcclusionQuery() {
	C.wgpuRenderPassEncoderEndOcclusionQuery(p.use().ref)
	runtime.KeepAlive(p)
}

func (p *RenderPassEncoder) EndPipelineStatisticsQuery() {
	C.wgpuRenderPassEncoderEndPipelineStatisticsQuery(p.use().ref)
	runtime.KeepAlive(p)
}

func (p *RenderPassEncoder) ExecuteBundles(bundles ...*RenderBundle) {
	defer runtime.KeepAlive(p)
	defer runtime.KeepAlive(bundles)

	bundlesCount := len(bundles)
	if bundlesCount == 0 {
		C.wgpuRenderPassEncoderExecuteBundles(p.use().ref, 0, nil)
		return
	}

	bundlesPtr, bundlesSlice := callocSlice[C.WGPURenderBundle](bundlesCount)
	defer free(bundlesPtr)

	for i, v := range bundles {
		bundlesSlice[i] = v.use().ref
	}

	C.wgpuRenderPassEncoderExecuteBundles(p.use().ref, C.size_t(bundlesCount), bundlesPtr)
}

func (p *RenderPassEncoder) InsertDebugMarker(markerLabel string) {
	markerLabelStr := C.CString(markerLabel)
	defer free(markerLabelStr)

	C.wgpuRenderPassEncoderInsertDebugMarker(p.use().ref, C.WGPUStringView{
		data:   markerLabelStr,
		length: C.WGPU_STRLEN,
	})
	runtime.KeepAlive(p)
}

func (p *RenderPassEncoder) PopDebugGroup() {
	C.wgpuRenderPassEncoderPopDebugGroup(p.use().ref)
	runtime.KeepAlive(p)
}

func (p *RenderPassEncoder) PushDebugGroup(groupLabel string) {
	groupLabelStr := C.CString(groupLabel)
	defer free(groupLabelStr)

	C.wgpuRenderPassEncoderPushDebugGroup(p.use().ref, C.WGPUStringView{
		data:   groupLabelStr,
		length: C.WGPU_STRLEN,
	})
	runtime.KeepAlive(p)
}

func (p *RenderPassEncoder) SetBindGroup(groupIndex uint32, group *BindGroup, dynamicOffsets []uint32) {
	dynamicOffsetCount := len(dynamicOffsets)
	if dynamicOffsetCount == 0 {
		C.wgpuRenderPassEncoderSetBindGroup(
			p.use().ref,
			C.uint32_t(groupIndex),
			group.use().ref,
			0,
			nil,
		)
	} else {
		C.wgpuRenderPassEncoderSetBindGroup(
			p.use().ref,
			C.uint32_t(groupIndex),
			group.use().ref,
			C.size_t(dynamicOffsetCount),
			(*C.uint32_t)(unsafe.Pointer(&dynamicOffsets[0])),
		)
	}
	runtime.KeepAlive(p)
	runtime.KeepAlive(group)
}

func (p *RenderPassEncoder) SetBlendConstant(color *Color) {
	c := C.WGPUColor{
		r: C.double(color.R),
		g: C.double(color.G),
		b: C.double(color.B),
		a: C.double(color.A),
	}
	C.wgpuRenderPassEncoderSetBlendConstant(p.use().ref, &c)
	runtime.KeepAlive(p)
}

// SetIndexBuffer sets the index buffer for the draws that follow.
// The size defaults to the rest of the buffer if it is 0 or WholeSize.
func (p *RenderPassEncoder) SetIndexBuffer(buffer *Buffer, format IndexFormat, offset uint64, size uint64) {
	C.wgpuRenderPassEncoderSetIndexBuffer(
		p.use().ref,
		buffer.use().ref,
		C.WGPUIndexFormat(format),
		C.uint64_t(offset),
		C.uint64_t(cmp.Or(size, WholeSize)),
	)
	runtime.KeepAlive(p)
	runtime.KeepAlive(buffer)
}

func (p *RenderPassEncoder) SetPipeline(pipeline *RenderPipeline) {
	C.wgpuRenderPassEncoderSetPipeline(p.use().ref, pipeline.use().ref)
	runtime.KeepAlive(p)
	runtime.KeepAlive(pipeline)
}

func (p *RenderPassEncoder) SetScissorRect(x, y, width, height uint32) {
	C.wgpuRenderPassEncoderSetScissorRect(
		p.use().ref,
		C.uint32_t(x),
		C.uint32_t(y),
		C.uint32_t(width),
		C.uint32_t(height),
	)
	runtime.KeepAlive(p)
}

func (p *RenderPassEncoder) SetStencilReference(reference uint32) {
	C.wgpuRenderPassEncoderSetStencilReference(p.use().ref, C.uint32_t(reference))
	runtime.KeepAlive(p)
}

// SetVertexBuffer sets the vertex buffer of the slot for the draws that follow.
// The size defaults to the rest of the buffer if it is 0 or WholeSize.
func (p *RenderPassEncoder) SetVertexBuffer(slot uint32, buffer *Buffer, offset uint64, size uint64) {
	C.wgpuRenderPassEncoderSetVertexBuffer(
		p.use().ref,
		C.uint32_t(slot),
		buffer.use().ref,
		C.uint64_t(offset),
		C.uint64_t(cmp.Or(size, WholeSize)),
	)
	runtime.KeepAlive(p)
	runtime.KeepAlive(buffer)
}

func (p *RenderPassEncoder) SetViewport(x, y, width, height, minDepth, maxDepth float32) {
	C.wgpuRenderPassEncoderSetViewport(
		p.use().ref,
		C.float(x),
		C.float(y),
		C.float(width),
		C.float(height),
		C.float(minDepth),
		C.float(maxDepth),
	)
	runtime.KeepAlive(p)
}

func (p *RenderPassEncoder) SetImmediates(offset uint32, data []byte) {
	defer runtime.KeepAlive(p)

	size := len(data)
	if size == 0 {
		C.wgpuRenderPassEncoderSetImmediates(
			p.use().ref,
			C.uint32_t(offset),
			nil,
			0,
		)
		return
	}

	C.wgpuRenderPassEncoderSetImmediates(
		p.use().ref,
		C.uint32_t(offset),
		unsafe.Pointer(&data[0]),
		C.size_t(size),
	)
}

func (p *RenderPassEncoder) MultiDrawIndirect(buffer *Buffer, offset uint64, count uint32) {
	C.wgpuRenderPassEncoderMultiDrawIndirect(
		p.use().ref,
		buffer.use().ref,
		C.uint64_t(offset),
		C.uint32_t(count),
	)
	runtime.KeepAlive(p)
	runtime.KeepAlive(buffer)
}

func (p *RenderPassEncoder) MultiDrawIndexedIndirect(buffer *Buffer, offset uint64, count uint32) {
	C.wgpuRenderPassEncoderMultiDrawIndexedIndirect(
		p.use().ref,
		buffer.use().ref,
		C.uint64_t(offset),
		C.uint32_t(count),
	)
	runtime.KeepAlive(p)
	runtime.KeepAlive(buffer)
}

func (p *RenderPassEncoder) MultiDrawIndirectCount(buffer *Buffer, offset uint64, countBuffer *Buffer, countBufferOffset uint64, maxCount uint32) {
	C.wgpuRenderPassEncoderMultiDrawIndirectCount(
		p.use().ref,
		buffer.use().ref,
		C.uint64_t(offset),
		countBuffer.use().ref,
		C.uint64_t(countBufferOffset),
		C.uint32_t(maxCount),
	)
	runtime.KeepAlive(p)
	runtime.KeepAlive(buffer)
	runtime.KeepAlive(countBuffer)
}

func (p *RenderPassEncoder) MultiDrawIndexedIndirectCount(buffer *Buffer, offset uint64, countBuffer *Buffer, countBufferOffset uint64, maxCount uint32) {
	C.wgpuRenderPassEncoderMultiDrawIndexedIndirectCount(
		p.use().ref,
		buffer.use().ref,
		C.uint64_t(offset),
		countBuffer.use().ref,
		C.uint64_t(countBufferOffset),
		C.uint32_t(maxCount),
	)
	runtime.KeepAlive(p)
	runtime.KeepAlive(buffer)
	runtime.KeepAlive(countBuffer)
}
