//go:build !js

package wgpu

/*

#include <stdlib.h>
#include <wgpu.h>

#include "callbacks.h"

*/
import "C"
import (
	"fmt"
	"runtime"
	"unsafe"
)

func CreateInstance(descriptor *InstanceDescriptor) *Instance {
	var desc C.WGPUInstanceDescriptor

	if descriptor != nil {
		instanceExtras := callocOne[C.WGPUInstanceExtras]()
		defer free(instanceExtras)

		instanceExtras.chain.next = nil
		instanceExtras.chain.sType = C.WGPUSType_InstanceExtras
		instanceExtras.backends = C.WGPUInstanceBackend(descriptor.Backends)
		instanceExtras.dx12ShaderCompiler = C.WGPUDx12Compiler(descriptor.Dx12ShaderCompiler)

		if descriptor.DxcPath != "" {
			dxcPath := C.CString(descriptor.DxcPath)
			defer free(dxcPath)

			instanceExtras.dxcPath.data = dxcPath
			instanceExtras.dxcPath.length = C.WGPU_STRLEN
		}

		desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(instanceExtras))
	}

	ref := C.wgpuCreateInstance(&desc)
	if ref == nil {
		panic("Failed to acquire Instance")
	}

	return newInstance(ref)
}

type SurfaceSourceWindowsHWND struct {
	Hinstance unsafe.Pointer
	Hwnd      unsafe.Pointer
}

type SurfaceSourceXcbWindow struct {
	Connection unsafe.Pointer
	Window     uint32
}

type SurfaceSourceXlibWindow struct {
	Display unsafe.Pointer
	Window  uint32
}

type SurfaceSourceMetalLayer struct {
	Layer unsafe.Pointer
}

type SurfaceSourceWaylandSurface struct {
	Display unsafe.Pointer
	Surface unsafe.Pointer
}

type SurfaceSourceAndroidNativeWindow struct {
	Window unsafe.Pointer
}

type SurfaceDescriptor struct {
	Label string

	WindowsHWND         *SurfaceSourceWindowsHWND
	XcbWindow           *SurfaceSourceXcbWindow
	XlibWindow          *SurfaceSourceXlibWindow
	MetalLayer          *SurfaceSourceMetalLayer
	WaylandSurface      *SurfaceSourceWaylandSurface
	AndroidNativeWindow *SurfaceSourceAndroidNativeWindow
}

func (g *Instance) CreateSurface(descriptor *SurfaceDescriptor) *Surface {
	defer runtime.KeepAlive(g)

	var desc C.WGPUSurfaceDescriptor

	if descriptor != nil {
		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		if descriptor.WindowsHWND != nil {
			windowsHWND := callocOne[C.WGPUSurfaceSourceWindowsHWND]()
			defer free(windowsHWND)

			windowsHWND.chain.next = nil
			windowsHWND.chain.sType = C.WGPUSType_SurfaceSourceWindowsHWND
			windowsHWND.hinstance = descriptor.WindowsHWND.Hinstance
			windowsHWND.hwnd = descriptor.WindowsHWND.Hwnd

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(windowsHWND))
		}

		if descriptor.XcbWindow != nil {
			xcbWindow := callocOne[C.WGPUSurfaceSourceXCBWindow]()
			defer free(xcbWindow)

			xcbWindow.chain.next = nil
			xcbWindow.chain.sType = C.WGPUSType_SurfaceSourceXCBWindow
			xcbWindow.connection = descriptor.XcbWindow.Connection
			xcbWindow.window = C.uint32_t(descriptor.XcbWindow.Window)

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(xcbWindow))
		}

		if descriptor.XlibWindow != nil {
			xlibWindow := callocOne[C.WGPUSurfaceSourceXlibWindow]()
			defer free(xlibWindow)

			xlibWindow.chain.next = nil
			xlibWindow.chain.sType = C.WGPUSType_SurfaceSourceXlibWindow
			xlibWindow.display = descriptor.XlibWindow.Display
			xlibWindow.window = C.uint64_t(descriptor.XlibWindow.Window)

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(xlibWindow))
		}

		if descriptor.MetalLayer != nil {
			metalLayer := callocOne[C.WGPUSurfaceSourceMetalLayer]()
			defer free(metalLayer)

			metalLayer.chain.next = nil
			metalLayer.chain.sType = C.WGPUSType_SurfaceSourceMetalLayer
			metalLayer.layer = descriptor.MetalLayer.Layer

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(metalLayer))
		}

		if descriptor.WaylandSurface != nil {
			waylandSurface := callocOne[C.WGPUSurfaceSourceWaylandSurface]()
			defer free(waylandSurface)

			waylandSurface.chain.next = nil
			waylandSurface.chain.sType = C.WGPUSType_SurfaceSourceWaylandSurface
			waylandSurface.display = descriptor.WaylandSurface.Display
			waylandSurface.surface = descriptor.WaylandSurface.Surface

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(waylandSurface))
		}

		if descriptor.AndroidNativeWindow != nil {
			androidNativeWindow := callocOne[C.WGPUSurfaceSourceAndroidNativeWindow]()
			defer free(androidNativeWindow)

			androidNativeWindow.chain.next = nil
			androidNativeWindow.chain.sType = C.WGPUSType_SurfaceSourceAndroidNativeWindow
			androidNativeWindow.window = descriptor.AndroidNativeWindow.Window

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(androidNativeWindow))
		}
	}

	ref := C.wgpuInstanceCreateSurface(g.use().ref, &desc)
	if ref == nil {
		panic("Failed to acquire Surface")
	}
	return newSurface(ref, nil)
}

type requestAdapterCb func(status RequestAdapterStatus, adapter *Adapter, message string)

//export gowebgpu_request_adapter_callback_go
func gowebgpu_request_adapter_callback_go(status C.WGPURequestAdapterStatus, adapter C.WGPUAdapter, message C.WGPUStringView, userdata unsafe.Pointer) {
	handle := lookupHandle(userdata)
	defer handle.Delete()

	cb, ok := handle.Value().(requestAdapterCb)
	if ok {
		adapter := newAdapter(adapter)
		cb(RequestAdapterStatus(status), adapter, C.GoStringN(message.data, C.int(message.length)))
	}
}

func (g *Instance) RequestAdapter(options *RequestAdapterOptions) (*Adapter, error) {
	defer runtime.KeepAlive(g)
	defer runtime.KeepAlive(options)

	var opts *C.WGPURequestAdapterOptions

	if options != nil {
		opts = &C.WGPURequestAdapterOptions{}

		if options.CompatibleSurface != nil {
			opts.compatibleSurface = options.CompatibleSurface.use().ref
		}
		opts.powerPreference = C.WGPUPowerPreference(options.PowerPreference)
		opts.forceFallbackAdapter = cBool(options.ForceFallbackAdapter)
		opts.backendType = C.WGPUBackendType(options.BackendType)
	}

	var status RequestAdapterStatus
	var adapter *Adapter
	var message string

	var cb requestAdapterCb = func(s RequestAdapterStatus, a *Adapter, m string) {
		status = s
		adapter = a
		message = m
	}
	handle := newHandle(cb)
	C.wgpuInstanceRequestAdapter(g.use().ref, opts, C.WGPURequestAdapterCallbackInfo{
		mode:      C.WGPUCallbackMode_AllowSpontaneous,
		callback:  C.WGPURequestAdapterCallback(C.gowebgpu_request_adapter_callback_c),
		userdata1: handle.ToPointer(),
	})

	if status != RequestAdapterStatusSuccess {
		return nil, fmt.Errorf("failed to request adapter: %s: %s", status, message)
	}
	return adapter, nil
}

func (g *Instance) EnumerateAdapters(options *InstanceEnumerateAdapterOptons) []*Adapter {
	defer runtime.KeepAlive(g)

	var opts *C.WGPUInstanceEnumerateAdapterOptions
	if options != nil {
		opts = &C.WGPUInstanceEnumerateAdapterOptions{
			backends: C.WGPUInstanceBackend(options.Backends),
		}
	}

	size := C.wgpuInstanceEnumerateAdapters(g.use().ref, opts, nil)
	if size == 0 {
		return nil
	}

	adapterRefs := make([]C.WGPUAdapter, size)
	C.wgpuInstanceEnumerateAdapters(g.use().ref, opts, (*C.WGPUAdapter)(unsafe.Pointer(&adapterRefs[0])))

	adapters := make([]*Adapter, size)
	for i, ref := range adapterRefs {
		adapters[i] = newAdapter(ref)
	}
	return adapters
}

type RegistryReport struct {
	NumAllocated        uint64
	NumKeptFromUser     uint64
	NumReleasedFromUser uint64
	ElementSize         uint64
}

type HubReport struct {
	Adapters         RegistryReport
	Devices          RegistryReport
	PipelineLayouts  RegistryReport
	ShaderModules    RegistryReport
	BindGroupLayouts RegistryReport
	BindGroups       RegistryReport
	CommandBuffers   RegistryReport
	RenderBundles    RegistryReport
	RenderPipelines  RegistryReport
	ComputePipelines RegistryReport
	PipelineCaches   RegistryReport
	QuerySets        RegistryReport
	Buffers          RegistryReport
	Textures         RegistryReport
	TextureViews     RegistryReport
	Samplers         RegistryReport
}

type GlobalReport struct {
	Surfaces RegistryReport
	Hub      *HubReport
}

// GenerateReport returns only zeros since wgpu-native v31, as wgpu does not count its
// objects anymore.
//
// Deprecated: the report has no information, and wgpu-native logs a warning on every call.
func (g *Instance) GenerateReport() GlobalReport {
	defer runtime.KeepAlive(g)

	var r C.WGPUGlobalReport
	C.wgpuGenerateReport(g.use().ref, &r)

	mapRegistryReport := func(creport C.WGPURegistryReport) RegistryReport {
		return RegistryReport{
			NumAllocated:        uint64(creport.numAllocated),
			NumKeptFromUser:     uint64(creport.numKeptFromUser),
			NumReleasedFromUser: uint64(creport.numReleasedFromUser),
			ElementSize:         uint64(creport.elementSize),
		}
	}

	mapHubReport := func(creport C.WGPUHubReport) *HubReport {
		return &HubReport{
			Adapters:         mapRegistryReport(creport.adapters),
			Devices:          mapRegistryReport(creport.devices),
			PipelineLayouts:  mapRegistryReport(creport.pipelineLayouts),
			ShaderModules:    mapRegistryReport(creport.shaderModules),
			BindGroupLayouts: mapRegistryReport(creport.bindGroupLayouts),
			BindGroups:       mapRegistryReport(creport.bindGroups),
			CommandBuffers:   mapRegistryReport(creport.commandBuffers),
			RenderBundles:    mapRegistryReport(creport.renderBundles),
			RenderPipelines:  mapRegistryReport(creport.renderPipelines),
			ComputePipelines: mapRegistryReport(creport.computePipelines),
			PipelineCaches:   mapRegistryReport(creport.pipelineCaches),
			QuerySets:        mapRegistryReport(creport.querySets),
			Buffers:          mapRegistryReport(creport.buffers),
			Textures:         mapRegistryReport(creport.textures),
			TextureViews:     mapRegistryReport(creport.textureViews),
			Samplers:         mapRegistryReport(creport.samplers),
		}
	}

	report := GlobalReport{
		Surfaces: mapRegistryReport(r.surfaces),
		Hub:      mapHubReport(r.hub),
	}

	return report
}
