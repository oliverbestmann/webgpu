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

// newNativeLimitsChain allocates a WGPUNativeLimits with every limit undefined.
// The caller frees it.
func newNativeLimitsChain() *C.WGPUNativeLimits {
	nativeLimits := callocOne[C.WGPUNativeLimits]()
	*nativeLimits = initNativeLimits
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

			*requiredLimits = initLimits
			setIfSet(&requiredLimits.maxTextureDimension1D, l.MaxTextureDimension1D)
			setIfSet(&requiredLimits.maxTextureDimension2D, l.MaxTextureDimension2D)
			setIfSet(&requiredLimits.maxTextureDimension3D, l.MaxTextureDimension3D)
			setIfSet(&requiredLimits.maxTextureArrayLayers, l.MaxTextureArrayLayers)
			setIfSet(&requiredLimits.maxBindGroups, l.MaxBindGroups)
			setIfSet(&requiredLimits.maxBindingsPerBindGroup, l.MaxBindingsPerBindGroup)
			setIfSet(&requiredLimits.maxDynamicUniformBuffersPerPipelineLayout, l.MaxDynamicUniformBuffersPerPipelineLayout)
			setIfSet(&requiredLimits.maxDynamicStorageBuffersPerPipelineLayout, l.MaxDynamicStorageBuffersPerPipelineLayout)
			setIfSet(&requiredLimits.maxSampledTexturesPerShaderStage, l.MaxSampledTexturesPerShaderStage)
			setIfSet(&requiredLimits.maxSamplersPerShaderStage, l.MaxSamplersPerShaderStage)
			setIfSet(&requiredLimits.maxStorageBuffersPerShaderStage, l.MaxStorageBuffersPerShaderStage)
			setIfSet(&requiredLimits.maxStorageTexturesPerShaderStage, l.MaxStorageTexturesPerShaderStage)
			setIfSet(&requiredLimits.maxUniformBuffersPerShaderStage, l.MaxUniformBuffersPerShaderStage)
			setIfSet(&requiredLimits.maxUniformBufferBindingSize, l.MaxUniformBufferBindingSize)
			setIfSet(&requiredLimits.maxStorageBufferBindingSize, l.MaxStorageBufferBindingSize)
			setIfSet(&requiredLimits.minUniformBufferOffsetAlignment, l.MinUniformBufferOffsetAlignment)
			setIfSet(&requiredLimits.minStorageBufferOffsetAlignment, l.MinStorageBufferOffsetAlignment)
			setIfSet(&requiredLimits.maxVertexBuffers, l.MaxVertexBuffers)
			setIfSet(&requiredLimits.maxBufferSize, l.MaxBufferSize)
			setIfSet(&requiredLimits.maxVertexAttributes, l.MaxVertexAttributes)
			setIfSet(&requiredLimits.maxVertexBufferArrayStride, l.MaxVertexBufferArrayStride)
			setIfSet(&requiredLimits.maxInterStageShaderVariables, l.MaxInterStageShaderVariables)
			setIfSet(&requiredLimits.maxColorAttachments, l.MaxColorAttachments)
			setIfSet(&requiredLimits.maxColorAttachmentBytesPerSample, l.MaxColorAttachmentBytesPerSample)
			setIfSet(&requiredLimits.maxComputeWorkgroupStorageSize, l.MaxComputeWorkgroupStorageSize)
			setIfSet(&requiredLimits.maxComputeInvocationsPerWorkgroup, l.MaxComputeInvocationsPerWorkgroup)
			setIfSet(&requiredLimits.maxComputeWorkgroupSizeX, l.MaxComputeWorkgroupSizeX)
			setIfSet(&requiredLimits.maxComputeWorkgroupSizeY, l.MaxComputeWorkgroupSizeY)
			setIfSet(&requiredLimits.maxComputeWorkgroupSizeZ, l.MaxComputeWorkgroupSizeZ)
			setIfSet(&requiredLimits.maxComputeWorkgroupsPerDimension, l.MaxComputeWorkgroupsPerDimension)
			setIfSet(&requiredLimits.maxImmediateSize, l.MaxImmediateSize)
			desc.requiredLimits = requiredLimits

			nativeLimits := newNativeLimitsChain()
			defer free(nativeLimits)

			setIfSet(&nativeLimits.maxNonSamplerBindings, l.MaxNonSamplerBindings)
			setIfSet(&nativeLimits.maxBindingArrayElementsPerShaderStage, l.MaxBindingArrayElementsPerShaderStage)
			setIfSet(&nativeLimits.maxBindingArraySamplerElementsPerShaderStage, l.MaxBindingArraySamplerElementsPerShaderStage)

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
