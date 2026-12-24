//go:build !js

package wgpu

/*

#include <stdlib.h>
#include "gen_wgpu_wrappers.h"

#cgo noescape wgpuTextureViewRelease
#cgo nocallback wgpuTextureViewRelease

#cgo noescape go_wgpuTextureCreateView
#cgo nocallback go_wgpuTextureCreateView

*/
import "C"
import (
	"cmp"
	"runtime"
)

//go:noinline
func (g *Texture) initView(view *TextureView, descriptor *TextureViewDescriptor) error {
	defer runtime.KeepAlive(g)

	var desc *C.WGPUTextureViewDescriptor

	if descriptor != nil {
		// wgpu-native aborts the process if one of the counts is 0
		desc = &C.WGPUTextureViewDescriptor{
			format:          C.WGPUTextureFormat(descriptor.Format),
			dimension:       C.WGPUTextureViewDimension(descriptor.Dimension),
			baseMipLevel:    C.uint32_t(descriptor.BaseMipLevel),
			mipLevelCount:   C.uint32_t(cmp.Or(descriptor.MipLevelCount, MipLevelCountUndefined)),
			baseArrayLayer:  C.uint32_t(descriptor.BaseArrayLayer),
			arrayLayerCount: C.uint32_t(cmp.Or(descriptor.ArrayLayerCount, ArrayLayerCountUndefined)),
			aspect:          C.WGPUTextureAspect(descriptor.Aspect),
		}

		label := stringViewOf(descriptor.Label)
		defer label.Release()
		desc.label = label.ToC()
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuTextureCreateView(
		g.use().device,
		errh.ToPointer(),
		g.use().ref,
		desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuTextureViewRelease(ref)
		return err
	}

	view.init(ref)
	return nil
}

func (g *Texture) Destroy() {
	C.wgpuTextureDestroy(g.use().ref)
	runtime.KeepAlive(g)
}

func (g *Texture) GetDepthOrArrayLayers() uint32 {
	defer runtime.KeepAlive(g)

	return uint32(C.wgpuTextureGetDepthOrArrayLayers(g.use().ref))
}

func (g *Texture) GetDimension() TextureDimension {
	defer runtime.KeepAlive(g)

	return TextureDimension(C.wgpuTextureGetDimension(g.use().ref))
}

func (g *Texture) GetFormat() TextureFormat {
	defer runtime.KeepAlive(g)

	return TextureFormat(C.wgpuTextureGetFormat(g.use().ref))
}

func (g *Texture) GetHeight() uint32 {
	defer runtime.KeepAlive(g)

	return uint32(C.wgpuTextureGetHeight(g.use().ref))
}

func (g *Texture) GetMipLevelCount() uint32 {
	defer runtime.KeepAlive(g)

	return uint32(C.wgpuTextureGetMipLevelCount(g.use().ref))
}

func (g *Texture) GetSampleCount() uint32 {
	defer runtime.KeepAlive(g)

	return uint32(C.wgpuTextureGetSampleCount(g.use().ref))
}

func (g *Texture) GetUsage() TextureUsage {
	defer runtime.KeepAlive(g)

	return TextureUsage(C.wgpuTextureGetUsage(g.use().ref))
}

func (g *Texture) GetWidth() uint32 {
	defer runtime.KeepAlive(g)

	return uint32(C.wgpuTextureGetWidth(g.use().ref))
}
