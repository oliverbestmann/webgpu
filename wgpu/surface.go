//go:build !js

package wgpu

/*
#include <stdlib.h>
#include "gen_wgpu_wrappers.h"
*/
import "C"
import (
	"cmp"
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
			usage:       C.WGPUTextureUsage(cmp.Or(config.Usage, TextureUsageRenderAttachment)),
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

// wgpu may run callbacks during the call, which can move the stack. So the result can't
// be on the stack, and gets reused instead.
var surfaceTextures = makeTypedPool[C.WGPUSurfaceTexture]()

// initCurrentTexture initializes current.Texture, or sets it to nil if there is no texture.
//
//go:noinline
func (g *Surface) initCurrentTexture(current *SurfaceTexture) error {
	defer runtime.KeepAlive(g)

	s := g.use()
	if s.device == nil {
		return errors.New("surface not configured")
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	surfaceTexture := surfaceTextures.GetZeroed()
	defer surfaceTextures.Put(surfaceTexture)

	C.go_wgpuSurfaceGetCurrentTexture(
		s.device,
		errh.ToPointer(),
		s.ref,
		surfaceTexture,
	)
	if err := errh.ToError(); err != nil {
		if surfaceTexture.texture != nil {
			C.wgpuTextureRelease(surfaceTexture.texture)
		}

		return err
	}

	current.Status = SurfaceGetCurrentTextureStatus(surfaceTexture.status)

	if surfaceTexture.texture == nil {
		current.Texture = nil
		return nil
	}

	C.wgpuDeviceAddRef(s.device)
	current.Texture.init(surfaceTexture.texture, s.device)

	// See the doc comment of TryGetCurrentTexture. wgpu-native keeps one presented flag
	// per surface and resets it on acquire, so the release timing decides whether the
	// frame is discarded.
	current.Texture.state.keepOnGC = true

	return nil
}

func (g *Surface) Present() {
	C.wgpuSurfacePresent(g.use().ref)
	runtime.KeepAlive(g)
}
