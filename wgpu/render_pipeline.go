//go:build !js

package wgpu

/*

#include <stdlib.h>
#include <wgpu.h>

*/
import "C"
import "runtime"

func (g *RenderPipeline) GetBindGroupLayout(groupIndex uint32) *BindGroupLayout {
	defer runtime.KeepAlive(g)

	ref := C.wgpuRenderPipelineGetBindGroupLayout(g.ref, C.uint32_t(groupIndex))
	if ref == nil {
		panic("Failed to acquire BindGroupLayout")
	}

	return releaseOnGC(&BindGroupLayout{ref: ref})
}
