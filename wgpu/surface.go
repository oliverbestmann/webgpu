//go:build !js

package wgpu

/*
#include <stdlib.h>
#include "gen_wgpu_wrappers.h"
*/
import "C"
import (
	"errors"
	"runtime"
	"unsafe"
)

func (g *Surface) GetCapabilities(adapter *Adapter) (ret SurfaceCapabilities) {
	defer runtime.KeepAlive(g)
	defer runtime.KeepAlive(adapter)

	// wgpu-native allocates the arrays on every call (NULL when empty), they must
	// be freed with wgpuSurfaceCapabilitiesFreeMembers.
	var caps C.WGPUSurfaceCapabilities
	if C.wgpuSurfaceGetCapabilities(g.ref, adapter.ref, &caps) != C.WGPUStatus_Success {
		return
	}
	defer C.wgpuSurfaceCapabilitiesFreeMembers(caps)

	if caps.formatCount > 0 {
		formatsTmp := unsafe.Slice((*TextureFormat)(caps.formats), caps.formatCount)
		ret.Formats = make([]TextureFormat, caps.formatCount)
		copy(ret.Formats, formatsTmp)
	}
	if caps.presentModeCount > 0 {
		presentModesTmp := unsafe.Slice((*PresentMode)(caps.presentModes), caps.presentModeCount)
		ret.PresentModes = make([]PresentMode, caps.presentModeCount)
		copy(ret.PresentModes, presentModesTmp)
	}
	if caps.alphaModeCount > 0 {
		alphaModesTmp := unsafe.Slice((*CompositeAlphaMode)(caps.alphaModes), caps.alphaModeCount)
		ret.AlphaModes = make([]CompositeAlphaMode, caps.alphaModeCount)
		copy(ret.AlphaModes, alphaModesTmp)
	}

	return
}

func (g *Surface) Configure(device *Device, config *SurfaceConfiguration) {
	if g.device != nil {
		// release previously referenced device
		C.wgpuDeviceRelease(g.device)
		g.device = nil
	}

	g.device = device.addRef()

	var pinner runtime.Pinner
	defer pinner.Unpin()

	var cfg *C.WGPUSurfaceConfiguration
	if config != nil {
		var nextInChain *C.WGPUSurfaceConfigurationExtras

		if config.DesiredMaximumFrameLatency > 0 {
			nextInChain = &C.WGPUSurfaceConfigurationExtras{
				chain: C.WGPUChainedStruct{
					sType: C.WGPUSType_SurfaceConfigurationExtras,
				},
				desiredMaximumFrameLatency: C.uint32_t(config.DesiredMaximumFrameLatency),
			}

			pinner.Pin(nextInChain)
		}

		cfg = &C.WGPUSurfaceConfiguration{
			device:      g.device,
			format:      C.WGPUTextureFormat(config.Format),
			usage:       C.WGPUTextureUsage(config.Usage),
			alphaMode:   C.WGPUCompositeAlphaMode(config.AlphaMode),
			width:       C.uint32_t(config.Width),
			height:      C.uint32_t(config.Height),
			presentMode: C.WGPUPresentMode(config.PresentMode),
			nextInChain: (*C.WGPUChainedStruct)(unsafe.Pointer(nextInChain)),
		}

		if len(config.ViewFormats) > 0 {
			pinner.Pin(&config.ViewFormats[0])

			cfg.viewFormatCount = C.size_t(len(config.ViewFormats))
			cfg.viewFormats = (*C.WGPUTextureFormat)(&config.ViewFormats[0])
		}
	}

	C.wgpuSurfaceConfigure(g.ref, cfg)
	runtime.KeepAlive(g)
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
func (g *Surface) TryGetCurrentTexture() (SurfaceTexture, error) {
	defer runtime.KeepAlive(g)

	if g.device == nil {
		return SurfaceTexture{}, errors.New("surface not configured")
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	var surfaceTexture C.WGPUSurfaceTexture
	C.go_wgpuSurfaceGetCurrentTexture(
		g.device,
		errh.ToPointer(),
		g.ref,
		&surfaceTexture,
	)
	if err := errh.ToError(); err != nil {
		if surfaceTexture.texture != nil {
			C.wgpuTextureRelease(surfaceTexture.texture)
		}

		return SurfaceTexture{}, err
	}

	status := SurfaceGetCurrentTextureStatus(surfaceTexture.status)

	var texture *Texture
	if surfaceTexture.texture != nil {
		C.wgpuDeviceAddRef(g.device)

		// No releaseOnGC, see the doc comment. wgpu-native keeps one presented flag per
		// surface and resets it on acquire, so the release timing decides whether the
		// frame is discarded.
		texture = &Texture{device: g.device, ref: surfaceTexture.texture}
	}

	return SurfaceTexture{Texture: texture, Status: status}, nil
}

func (g *Surface) Present() {
	C.wgpuSurfacePresent(g.ref)
	runtime.KeepAlive(g)
}
