//go:build !js

package wgpu

// #include "gen_wgpu_wrappers.h"
import "C"

// The defaults of webgpu.h. Reading a macro is a cgo call, so this happens only once.
// Always assign the fields where 0 is a valid value, like the masks and lodMaxClamp,
// because some of them have another default here.
var (
	initComputeState     = C.WGPU_COMPUTE_STATE_INIT
	initFragmentState    = C.WGPU_FRAGMENT_STATE_INIT
	initLimits           = C.WGPU_LIMITS_INIT
	initMultisampleState = C.WGPU_MULTISAMPLE_STATE_INIT
	initNativeLimits     = C.WGPU_NATIVE_LIMITS_INIT
	initSampler          = C.WGPU_SAMPLER_DESCRIPTOR_INIT
	initTexture          = C.WGPU_TEXTURE_DESCRIPTOR_INIT
	initTextureView      = C.WGPU_TEXTURE_VIEW_DESCRIPTOR_INIT
	initVertexState      = C.WGPU_VERTEX_STATE_INIT
)

// setIfSet keeps the default in field if value is 0.
func setIfSet[C, G ~uint16 | ~uint32 | ~uint64](field *C, value G) {
	if value != 0 {
		*field = C(value)
	}
}
