//go:build !js

package wgpu

// #include "gen_wgpu_wrappers.h"
import "C"
import "runtime"

func (g *ComputePipeline) GetBindGroupLayout(groupIndex uint32) *BindGroupLayout {
	defer runtime.KeepAlive(g)

	ref := C.wgpuComputePipelineGetBindGroupLayout(g.ref, C.uint32_t(groupIndex))
	if ref == nil {
		panic("Failed to acquire BindGroupLayout")
	}

	return releaseOnGC(&BindGroupLayout{ref: ref})
}
