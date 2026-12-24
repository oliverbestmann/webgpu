//go:build !js

package wgpu

/*

#include <stdlib.h>
#include <wgpu.h>

#include "callbacks.h"

// wgpuAdapterInfoFreeMembers takes the struct by value; calling it from C keeps
// that copy off the Go stack.
static inline void gowebgpu_adapter_info_free_members(WGPUAdapterInfo * info) {
  wgpuAdapterInfoFreeMembers(*info);
}

static inline void gowebgpu_supported_features_free_members(WGPUSupportedFeatures * features) {
  wgpuSupportedFeaturesFreeMembers(*features);
}

*/
import "C"
import (
	"cmp"
	"fmt"
	"runtime"
	"unsafe"
)

func (g *Adapter) GetFeatures() []FeatureName {
	defer runtime.KeepAlive(g)

	supported := callocOne[C.WGPUSupportedFeatures]()
	defer free(supported)

	C.wgpuAdapterGetFeatures(g.use().ref, supported)
	return takeFeatures(supported)
}

// takeFeatures copies the features and frees the array that wgpu-native allocated,
// which libc free must not touch. The struct lives in C memory, because an empty
// list comes back as a dangling pointer that the Go runtime rejects on a stack.
func takeFeatures(supported *C.WGPUSupportedFeatures) []FeatureName {
	defer C.gowebgpu_supported_features_free_members(supported)

	features := make([]FeatureName, supported.featureCount)
	if len(features) > 0 {
		copy(features, unsafe.Slice((*FeatureName)(unsafe.Pointer(supported.features)), len(features)))
	}

	return features
}

func (g *Adapter) GetLimits() Limits {
	defer runtime.KeepAlive(g)

	var limits C.WGPULimits

	nativeLimits := newNativeLimitsChain()
	defer free(nativeLimits)
	limits.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(nativeLimits))

	C.wgpuAdapterGetLimits(g.use().ref, &limits)

	return newLimits(&limits, nativeLimits)
}

func newLimits(limits *C.WGPULimits, nativeLimits *C.WGPUNativeLimits) Limits {
	return Limits{
		MaxTextureDimension1D:                     uint32(limits.maxTextureDimension1D),
		MaxTextureDimension2D:                     uint32(limits.maxTextureDimension2D),
		MaxTextureDimension3D:                     uint32(limits.maxTextureDimension3D),
		MaxTextureArrayLayers:                     uint32(limits.maxTextureArrayLayers),
		MaxBindGroups:                             uint32(limits.maxBindGroups),
		MaxBindingsPerBindGroup:                   uint32(limits.maxBindingsPerBindGroup),
		MaxDynamicUniformBuffersPerPipelineLayout: uint32(limits.maxDynamicUniformBuffersPerPipelineLayout),
		MaxDynamicStorageBuffersPerPipelineLayout: uint32(limits.maxDynamicStorageBuffersPerPipelineLayout),
		MaxSampledTexturesPerShaderStage:          uint32(limits.maxSampledTexturesPerShaderStage),
		MaxSamplersPerShaderStage:                 uint32(limits.maxSamplersPerShaderStage),
		MaxStorageBuffersPerShaderStage:           uint32(limits.maxStorageBuffersPerShaderStage),
		MaxStorageTexturesPerShaderStage:          uint32(limits.maxStorageTexturesPerShaderStage),
		MaxUniformBuffersPerShaderStage:           uint32(limits.maxUniformBuffersPerShaderStage),
		MaxUniformBufferBindingSize:               uint64(limits.maxUniformBufferBindingSize),
		MaxStorageBufferBindingSize:               uint64(limits.maxStorageBufferBindingSize),
		MinUniformBufferOffsetAlignment:           uint32(limits.minUniformBufferOffsetAlignment),
		MinStorageBufferOffsetAlignment:           uint32(limits.minStorageBufferOffsetAlignment),
		MaxVertexBuffers:                          uint32(limits.maxVertexBuffers),
		MaxBufferSize:                             uint64(limits.maxBufferSize),
		MaxVertexAttributes:                       uint32(limits.maxVertexAttributes),
		MaxVertexBufferArrayStride:                uint32(limits.maxVertexBufferArrayStride),
		MaxInterStageShaderVariables:              uint32(limits.maxInterStageShaderVariables),
		MaxColorAttachments:                       uint32(limits.maxColorAttachments),
		MaxColorAttachmentBytesPerSample:          uint32(limits.maxColorAttachmentBytesPerSample),
		MaxComputeWorkgroupStorageSize:            uint32(limits.maxComputeWorkgroupStorageSize),
		MaxComputeInvocationsPerWorkgroup:         uint32(limits.maxComputeInvocationsPerWorkgroup),
		MaxComputeWorkgroupSizeX:                  uint32(limits.maxComputeWorkgroupSizeX),
		MaxComputeWorkgroupSizeY:                  uint32(limits.maxComputeWorkgroupSizeY),
		MaxComputeWorkgroupSizeZ:                  uint32(limits.maxComputeWorkgroupSizeZ),
		MaxComputeWorkgroupsPerDimension:          uint32(limits.maxComputeWorkgroupsPerDimension),
		MaxImmediateSize:                          uint32(limits.maxImmediateSize),

		MaxNonSamplerBindings:                        uint32(nativeLimits.maxNonSamplerBindings),
		MaxBindingArrayElementsPerShaderStage:        uint32(nativeLimits.maxBindingArrayElementsPerShaderStage),
		MaxBindingArraySamplerElementsPerShaderStage: uint32(nativeLimits.maxBindingArraySamplerElementsPerShaderStage),
	}
}

// newNativeLimitsChain allocates a WGPUNativeLimits with the sType set and every
// limit undefined. wgpu-native ignores the chain without the sType. The caller frees it.
func newNativeLimitsChain() *C.WGPUNativeLimits {
	nativeLimits := callocOne[C.WGPUNativeLimits]()
	nativeLimits.chain.next = nil
	nativeLimits.chain.sType = C.WGPUSType_NativeLimits
	nativeLimits.maxNonSamplerBindings = C.WGPU_LIMIT_U32_UNDEFINED
	nativeLimits.maxBindingArrayElementsPerShaderStage = C.WGPU_LIMIT_U32_UNDEFINED
	nativeLimits.maxBindingArraySamplerElementsPerShaderStage = C.WGPU_LIMIT_U32_UNDEFINED
	return nativeLimits
}

func (g *Adapter) GetInfo() AdapterInfo {
	defer runtime.KeepAlive(g)

	// wgpu-native returns an empty string as a dangling pointer (0x1). The
	// struct lives in C memory, because the Go runtime aborts on such a pointer
	// when it copies a goroutine stack that holds one.
	info := callocOne[C.WGPUAdapterInfo]()
	defer free(info)

	C.wgpuAdapterGetInfo(g.use().ref, info)
	defer C.gowebgpu_adapter_info_free_members(info)

	return AdapterInfo{
		Vendor:       C.GoStringN(info.vendor.data, C.int(info.vendor.length)),
		Architecture: C.GoStringN(info.architecture.data, C.int(info.architecture.length)),
		Device:       C.GoStringN(info.device.data, C.int(info.device.length)),
		Description:  C.GoStringN(info.description.data, C.int(info.description.length)),
		AdapterType:  AdapterType(info.adapterType),
		BackendType:  BackendType(info.backendType),
		VendorId:     uint32(info.vendorID),
		DeviceId:     uint32(info.deviceID),
	}
}

func (g *Adapter) HasFeature(feature FeatureName) bool {
	defer runtime.KeepAlive(g)

	hasFeature := C.wgpuAdapterHasFeature(g.use().ref, C.WGPUFeatureName(feature))
	return goBool(hasFeature)
}

type requestDeviceCb func(status RequestDeviceStatus, device *Device, message string)

//export gowebgpu_request_device_callback_go
func gowebgpu_request_device_callback_go(status C.WGPURequestDeviceStatus, device C.WGPUDevice, message C.WGPUStringView, userdata unsafe.Pointer) {
	handle := lookupHandle(userdata)
	defer handle.Delete()

	cb, ok := handle.Value().(requestDeviceCb)
	if ok {
		device := newDevice(device)
		cb(RequestDeviceStatus(status), device, C.GoStringN(message.data, C.int(message.length)))
	}
}

//export gowebgpu_device_lost_callback_go
func gowebgpu_device_lost_callback_go(reason C.WGPUDeviceLostReason, message C.WGPUStringView, userdata unsafe.Pointer) {
	handle := lookupHandle(userdata)
	defer handle.Delete()

	cb, ok := handle.Value().(DeviceLostCallback)
	if ok {
		cb(DeviceLostReason(reason), C.GoStringN(message.data, C.int(message.length)))
	}
}

func (g *Adapter) RequestDevice(descriptor *DeviceDescriptor) (*Device, error) {
	defer runtime.KeepAlive(g)

	var desc *C.WGPUDeviceDescriptor = nil

	if descriptor != nil {
		desc = (*C.WGPUDeviceDescriptor)(C.calloc(1, C.size_t(unsafe.Sizeof(C.WGPUDeviceDescriptor{}))))
		defer C.free(unsafe.Pointer(desc))

		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		requiredFeatureCount := len(descriptor.RequiredFeatures)
		if requiredFeatureCount != 0 {
			requiredFeatures, requiredFeaturesSlice := callocSlice[C.WGPUFeatureName](requiredFeatureCount)
			defer free(requiredFeatures)

			for idx, feature := range descriptor.RequiredFeatures {
				requiredFeaturesSlice[idx] = C.WGPUFeatureName(feature)
			}

			desc.requiredFeatures = requiredFeatures
			desc.requiredFeatureCount = C.size_t(requiredFeatureCount)
		}

		if descriptor.RequiredLimits != nil {
			l := descriptor.RequiredLimits

			requiredLimits := callocOne[C.WGPULimits]()
			defer free(requiredLimits)

			// a limit of 0 is not set
			u32 := func(v uint32) C.uint32_t { return C.uint32_t(cmp.Or(v, LimitU32Undefined)) }
			u64 := func(v uint64) C.uint64_t { return C.uint64_t(cmp.Or(v, LimitU64Undefined)) }

			*requiredLimits = C.WGPULimits{
				maxTextureDimension1D:                     u32(l.MaxTextureDimension1D),
				maxTextureDimension2D:                     u32(l.MaxTextureDimension2D),
				maxTextureDimension3D:                     u32(l.MaxTextureDimension3D),
				maxTextureArrayLayers:                     u32(l.MaxTextureArrayLayers),
				maxBindGroups:                             u32(l.MaxBindGroups),
				maxBindingsPerBindGroup:                   u32(l.MaxBindingsPerBindGroup),
				maxDynamicUniformBuffersPerPipelineLayout: u32(l.MaxDynamicUniformBuffersPerPipelineLayout),
				maxDynamicStorageBuffersPerPipelineLayout: u32(l.MaxDynamicStorageBuffersPerPipelineLayout),
				maxSampledTexturesPerShaderStage:          u32(l.MaxSampledTexturesPerShaderStage),
				maxSamplersPerShaderStage:                 u32(l.MaxSamplersPerShaderStage),
				maxStorageBuffersPerShaderStage:           u32(l.MaxStorageBuffersPerShaderStage),
				maxStorageTexturesPerShaderStage:          u32(l.MaxStorageTexturesPerShaderStage),
				maxUniformBuffersPerShaderStage:           u32(l.MaxUniformBuffersPerShaderStage),
				maxUniformBufferBindingSize:               u64(l.MaxUniformBufferBindingSize),
				maxStorageBufferBindingSize:               u64(l.MaxStorageBufferBindingSize),
				minUniformBufferOffsetAlignment:           u32(l.MinUniformBufferOffsetAlignment),
				minStorageBufferOffsetAlignment:           u32(l.MinStorageBufferOffsetAlignment),
				maxVertexBuffers:                          u32(l.MaxVertexBuffers),
				maxBufferSize:                             u64(l.MaxBufferSize),
				maxVertexAttributes:                       u32(l.MaxVertexAttributes),
				maxVertexBufferArrayStride:                u32(l.MaxVertexBufferArrayStride),
				maxInterStageShaderVariables:              u32(l.MaxInterStageShaderVariables),
				maxColorAttachments:                       u32(l.MaxColorAttachments),
				maxColorAttachmentBytesPerSample:          u32(l.MaxColorAttachmentBytesPerSample),
				maxComputeWorkgroupStorageSize:            u32(l.MaxComputeWorkgroupStorageSize),
				maxComputeInvocationsPerWorkgroup:         u32(l.MaxComputeInvocationsPerWorkgroup),
				maxComputeWorkgroupSizeX:                  u32(l.MaxComputeWorkgroupSizeX),
				maxComputeWorkgroupSizeY:                  u32(l.MaxComputeWorkgroupSizeY),
				maxComputeWorkgroupSizeZ:                  u32(l.MaxComputeWorkgroupSizeZ),
				maxComputeWorkgroupsPerDimension:          u32(l.MaxComputeWorkgroupsPerDimension),
				maxImmediateSize:                          u32(l.MaxImmediateSize),
			}
			desc.requiredLimits = requiredLimits

			nativeLimits := newNativeLimitsChain()
			defer free(nativeLimits)

			nativeLimits.maxNonSamplerBindings = u32(l.MaxNonSamplerBindings)
			nativeLimits.maxBindingArrayElementsPerShaderStage = u32(l.MaxBindingArrayElementsPerShaderStage)
			nativeLimits.maxBindingArraySamplerElementsPerShaderStage = u32(l.MaxBindingArraySamplerElementsPerShaderStage)

			desc.requiredLimits.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(nativeLimits))
		}

		if descriptor.DeviceLostCallback != nil {
			handle := newHandle(descriptor.DeviceLostCallback)

			desc.deviceLostCallbackInfo = C.WGPUDeviceLostCallbackInfo{
				mode:      C.WGPUCallbackMode_AllowSpontaneous,
				callback:  C.WGPUDeviceLostCallback(C.gowebgpu_device_lost_callback_c),
				userdata1: handle.ToPointer(),
			}
		}

		if descriptor.TracePath != "" {
			deviceExtras := callocOne[C.WGPUDeviceExtras]()
			defer free(deviceExtras)

			deviceExtras.chain.next = nil
			deviceExtras.chain.sType = C.WGPUSType_DeviceExtras

			tracePath := C.CString(descriptor.TracePath)
			defer free(tracePath)

			deviceExtras.tracePath.data = tracePath
			deviceExtras.tracePath.length = C.WGPU_STRLEN

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(deviceExtras))
		}
	}

	var status RequestDeviceStatus
	var device *Device
	var message string

	var cb requestDeviceCb = func(s RequestDeviceStatus, d *Device, m string) {
		status = s
		device = d
		message = m
	}
	handle := newHandle(cb)
	C.wgpuAdapterRequestDevice(g.use().ref, desc, C.WGPURequestDeviceCallbackInfo{
		mode:      C.WGPUCallbackMode_AllowSpontaneous,
		callback:  C.WGPURequestDeviceCallback(C.gowebgpu_request_device_callback_c),
		userdata1: handle.ToPointer(),
	})

	if status != RequestDeviceStatusSuccess {
		return nil, fmt.Errorf("failed to request device: %s: %s", status, message)
	}

	return device, nil
}
