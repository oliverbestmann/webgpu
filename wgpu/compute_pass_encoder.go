//go:build !js

package wgpu

// #include "gen_wgpu_wrappers.h"
import "C"
import (
	"runtime"
	"unsafe"
)

func (p *ComputePassEncoder) BeginPipelineStatisticsQuery(querySet *QuerySet, queryIndex uint32) {
	C.wgpuComputePassEncoderBeginPipelineStatisticsQuery(p.use().ref, querySet.use().ref, C.uint32_t(queryIndex))
	runtime.KeepAlive(p)
	runtime.KeepAlive(querySet)
}

func (p *ComputePassEncoder) DispatchWorkgroups(workgroupCountX, workgroupCountY, workgroupCountZ uint32) {
	C.wgpuComputePassEncoderDispatchWorkgroups(p.use().ref, C.uint32_t(workgroupCountX), C.uint32_t(workgroupCountY), C.uint32_t(workgroupCountZ))
	runtime.KeepAlive(p)
}

func (p *ComputePassEncoder) DispatchWorkgroupsIndirect(indirectBuffer *Buffer, indirectOffset uint64) {
	C.wgpuComputePassEncoderDispatchWorkgroupsIndirect(p.use().ref, indirectBuffer.use().ref, C.uint64_t(indirectOffset))
	runtime.KeepAlive(p)
	runtime.KeepAlive(indirectBuffer)
}

// TryEnd ends the pass and releases it, even if it returns an error.
func (p *ComputePassEncoder) TryEnd() error {
	defer runtime.KeepAlive(p)

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuComputePassEncoderEnd(p.use().device, errh.ToPointer(), p.use().ref)
	p.Release()

	return errh.ToError()
}

func (p *ComputePassEncoder) EndPipelineStatisticsQuery() {
	C.wgpuComputePassEncoderEndPipelineStatisticsQuery(p.use().ref)
	runtime.KeepAlive(p)
}

func (p *ComputePassEncoder) InsertDebugMarker(markerLabel string) {
	label := stringViewOf(markerLabel)
	defer label.Release()

	C.wgpuComputePassEncoderInsertDebugMarker(p.use().ref, label.ToC())
	runtime.KeepAlive(p)
}

func (p *ComputePassEncoder) PopDebugGroup() {
	C.wgpuComputePassEncoderPopDebugGroup(p.use().ref)
	runtime.KeepAlive(p)
}

func (p *ComputePassEncoder) PushDebugGroup(groupLabel string) {
	label := stringViewOf(groupLabel)
	defer label.Release()

	C.wgpuComputePassEncoderPushDebugGroup(p.use().ref, label.ToC())
	runtime.KeepAlive(p)
}

func (p *ComputePassEncoder) SetBindGroup(groupIndex uint32, group *BindGroup, dynamicOffsets []uint32) {
	dynamicOffsetCount := len(dynamicOffsets)
	if dynamicOffsetCount == 0 {
		C.wgpuComputePassEncoderSetBindGroup(p.use().ref, C.uint32_t(groupIndex), group.use().ref, 0, nil)
	} else {
		C.wgpuComputePassEncoderSetBindGroup(
			p.use().ref, C.uint32_t(groupIndex), group.use().ref,
			C.size_t(dynamicOffsetCount), (*C.uint32_t)(unsafe.Pointer(&dynamicOffsets[0])),
		)
	}
	runtime.KeepAlive(p)
	runtime.KeepAlive(group)
}

func (p *ComputePassEncoder) SetPipeline(pipeline *ComputePipeline) {
	C.wgpuComputePassEncoderSetPipeline(p.use().ref, pipeline.use().ref)
	runtime.KeepAlive(p)
	runtime.KeepAlive(pipeline)
}
