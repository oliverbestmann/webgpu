//go:build !js

package wgpu

// #include "gen_wgpu_wrappers.h"
import "C"

// The defaults of webgpu.h. Reading a macro is a cgo call, so this happens only once.
// Always assign the fields where 0 is a valid value, like the masks and lodMaxClamp,
// because some of them have another default here.
var (
	initBindGroupEntry        = C.WGPU_BIND_GROUP_ENTRY_INIT
	initColorAttachment       = C.WGPU_RENDER_PASS_COLOR_ATTACHMENT_INIT
	initComputeState          = C.WGPU_COMPUTE_STATE_INIT
	initFragmentState         = C.WGPU_FRAGMENT_STATE_INIT
	initLimits                = C.WGPU_LIMITS_INIT
	initMultisampleState      = C.WGPU_MULTISAMPLE_STATE_INIT
	initNativeLimits          = C.WGPU_NATIVE_LIMITS_INIT
	initRenderBundleEncoder   = C.WGPU_RENDER_BUNDLE_ENCODER_DESCRIPTOR_INIT
	initSampler               = C.WGPU_SAMPLER_DESCRIPTOR_INIT
	initSurfaceConfiguration  = C.WGPU_SURFACE_CONFIGURATION_INIT
	initTexelCopyBufferLayout = C.WGPU_TEXEL_COPY_BUFFER_LAYOUT_INIT
	initTexture               = C.WGPU_TEXTURE_DESCRIPTOR_INIT
	initTextureView           = C.WGPU_TEXTURE_VIEW_DESCRIPTOR_INIT
	initVertexState           = C.WGPU_VERTEX_STATE_INIT
)

// setIfSet keeps the default in field if value is 0.
func setIfSet[C, G ~uint16 | ~uint32 | ~uint64](field *C, value G) {
	if value != 0 {
		*field = C(value)
	}
}
