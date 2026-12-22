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
	if C.wgpuSurfaceGetCapabilities(g.use().ref, adapter.use().ref, &caps) != C.WGPUStatus_Success {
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
	defer runtime.KeepAlive(g)

	s := g.use()
	previous := s.device
	s.device = device.addRef()

	if previous != nil {
		C.wgpuDeviceRelease(previous)
	}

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
			device:      s.device,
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

	C.wgpuSurfaceConfigure(s.ref, cfg)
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

	s := g.use()
	if s.device == nil {
		return SurfaceTexture{}, errors.New("surface not configured")
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	var surfaceTexture C.WGPUSurfaceTexture
	C.go_wgpuSurfaceGetCurrentTexture(
		s.device,
		errh.ToPointer(),
		s.ref,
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
		C.wgpuDeviceAddRef(s.device)
		texture = newTexture(surfaceTexture.texture, s.device)

		// See the doc comment. wgpu-native keeps one presented flag per surface and
		// resets it on acquire, so the release timing decides whether the frame is
		// discarded.
		texture.state.keepOnGC = true
	}

	return SurfaceTexture{Texture: texture, Status: status}, nil
}

func (g *Surface) Present() {
	C.wgpuSurfacePresent(g.use().ref)
	runtime.KeepAlive(g)
}
