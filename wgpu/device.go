//go:build !js

package wgpu

// #include "gen_wgpu_wrappers.h"
import "C"
import (
	"cmp"
	"runtime"
	"unsafe"
)

func (g *Device) TryCreateBindGroup(descriptor *BindGroupDescriptor) (*BindGroup, error) {
	defer runtime.KeepAlive(g)
	defer runtime.KeepAlive(descriptor)

	var desc C.WGPUBindGroupDescriptor

	if descriptor != nil {

		label := stringViewOf(descriptor.Label)
		defer label.Release()
		desc.label = label.ToC()

		if descriptor.Layout != nil {
			desc.layout = descriptor.Layout.use().ref
		}

		entryCount := len(descriptor.Entries)
		if entryCount > 0 {
			entries, entriesSlice := callocSlice[C.WGPUBindGroupEntry](entryCount)
			defer free(entries)

			for i, v := range descriptor.Entries {
				entry := C.WGPUBindGroupEntry{
					binding: C.uint32_t(v.Binding),
					offset:  C.uint64_t(v.Offset),
					size:    C.uint64_t(cmp.Or(v.Size, WholeSize)),
				}

				if v.Buffer != nil {
					entry.buffer = v.Buffer.use().ref
				}
				if v.Sampler != nil {
					entry.sampler = v.Sampler.use().ref
				}
				if v.TextureView != nil {
					entry.textureView = v.TextureView.use().ref
				}

				entriesSlice[i] = entry
			}

			desc.entryCount = C.size_t(entryCount)
			desc.entries = entries
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreateBindGroup(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		&desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuBindGroupRelease(ref)
		return nil, err
	}

	return newBindGroup(ref), nil
}

type BufferBindingLayout struct {
	Type             BufferBindingType
	HasDynamicOffset bool
	MinBindingSize   uint64
}

type SamplerBindingLayout struct {
	Type SamplerBindingType
}

type TextureBindingLayout struct {
	SampleType    TextureSampleType
	ViewDimension TextureViewDimension
	Multisampled  bool
}

type StorageTextureBindingLayout struct {
	Access        StorageTextureAccess
	Format        TextureFormat
	ViewDimension TextureViewDimension
}

type BindGroupLayoutEntry struct {
	Binding        uint32
	Visibility     ShaderStage
	Buffer         BufferBindingLayout
	Sampler        SamplerBindingLayout
	Texture        TextureBindingLayout
	StorageTexture StorageTextureBindingLayout
}

func (g *Device) TryCreateBindGroupLayout(descriptor *BindGroupLayoutDescriptor) (*BindGroupLayout, error) {
	defer runtime.KeepAlive(g)

	var desc C.WGPUBindGroupLayoutDescriptor

	if descriptor != nil {
		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		entryCount := len(descriptor.Entries)
		if entryCount > 0 {
			entries, entriesSlice := callocSlice[C.WGPUBindGroupLayoutEntry](entryCount)
			defer free(entries)

			for i, v := range descriptor.Entries {
				// a type of 0 means that the binding is not used, but here another field is set
				if v.Buffer != (BufferBindingLayout{}) {
					v.Buffer.Type = cmp.Or(v.Buffer.Type, BufferBindingTypeUndefined)
				}
				if v.Texture != (TextureBindingLayout{}) {
					v.Texture.SampleType = cmp.Or(v.Texture.SampleType, TextureSampleTypeUndefined)
				}
				if v.StorageTexture != (StorageTextureBindingLayout{}) {
					v.StorageTexture.Access = cmp.Or(v.StorageTexture.Access, StorageTextureAccessUndefined)
				}

				entriesSlice[i] = C.WGPUBindGroupLayoutEntry{
					nextInChain: nil,
					binding:     C.uint32_t(v.Binding),
					visibility:  C.WGPUShaderStage(v.Visibility),
					buffer: C.WGPUBufferBindingLayout{
						nextInChain:      nil,
						_type:            C.WGPUBufferBindingType(v.Buffer.Type),
						hasDynamicOffset: cBool(v.Buffer.HasDynamicOffset),
						minBindingSize:   C.uint64_t(v.Buffer.MinBindingSize),
					},
					sampler: C.WGPUSamplerBindingLayout{
						nextInChain: nil,
						_type:       C.WGPUSamplerBindingType(v.Sampler.Type),
					},
					texture: C.WGPUTextureBindingLayout{
						nextInChain:   nil,
						sampleType:    C.WGPUTextureSampleType(v.Texture.SampleType),
						viewDimension: C.WGPUTextureViewDimension(cmp.Or(v.Texture.ViewDimension, TextureViewDimension2D)),
						multisampled:  cBool(v.Texture.Multisampled),
					},
					storageTexture: C.WGPUStorageTextureBindingLayout{
						nextInChain:   nil,
						access:        C.WGPUStorageTextureAccess(v.StorageTexture.Access),
						format:        C.WGPUTextureFormat(v.StorageTexture.Format),
						viewDimension: C.WGPUTextureViewDimension(cmp.Or(v.StorageTexture.ViewDimension, TextureViewDimension2D)),
					},
				}
			}

			desc.entryCount = C.size_t(entryCount)
			desc.entries = (*C.WGPUBindGroupLayoutEntry)(entries)
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreateBindGroupLayout(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		&desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuBindGroupLayoutRelease(ref)
		return nil, err
	}

	return newBindGroupLayout(ref), nil
}

func (g *Device) TryCreateBuffer(descriptor *BufferDescriptor) (*Buffer, error) {
	defer runtime.KeepAlive(g)

	var desc C.WGPUBufferDescriptor

	if descriptor != nil {
		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		desc.usage = C.WGPUBufferUsage(descriptor.Usage)
		desc.size = C.uint64_t(descriptor.Size)
		desc.mappedAtCreation = cBool(descriptor.MappedAtCreation)
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreateBuffer(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		&desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuBufferRelease(ref)
		return nil, err
	}

	return newBuffer(ref, g.addRef()), nil
}

//go:noinline
func (g *Device) initCommandEncoder(encoder *CommandEncoder, descriptor *CommandEncoderDescriptor) error {
	defer runtime.KeepAlive(g)

	var desc C.WGPUCommandEncoderDescriptor

	if descriptor != nil && descriptor.Label != "" {
		label := stringViewOf(descriptor.Label)
		defer label.Release()
		desc.label = label.ToC()
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreateCommandEncoder(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		&desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuCommandEncoderRelease(ref)
		return err
	}

	encoder.init(ref, g.addRef())

	return nil
}

type ComputePipelineDescriptor struct {
	Label   string
	Layout  *PipelineLayout
	Compute ProgrammableStageDescriptor
}

func (g *Device) TryCreateComputePipeline(descriptor *ComputePipelineDescriptor) (*ComputePipeline, error) {
	defer runtime.KeepAlive(g)
	defer runtime.KeepAlive(descriptor)

	var desc C.WGPUComputePipelineDescriptor

	if descriptor != nil {
		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		if descriptor.Layout != nil {
			desc.layout = descriptor.Layout.use().ref
		}

		var compute C.WGPUComputeState
		if descriptor.Compute.Module != nil {
			compute.module = descriptor.Compute.Module.use().ref
		}
		// without data this length means that the entry point is not set
		compute.entryPoint.length = C.WGPU_STRLEN
		if descriptor.Compute.EntryPoint != "" {
			entryPoint := C.CString(descriptor.Compute.EntryPoint)
			defer free(entryPoint)

			compute.entryPoint.data = entryPoint
		}
		desc.compute = compute
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreateComputePipeline(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		&desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuComputePipelineRelease(ref)
		return nil, err
	}

	return newComputePipeline(ref), nil
}

type PipelineLayoutDescriptor struct {
	Label            string
	BindGroupLayouts []*BindGroupLayout

	// enable support for immediates
	EnableImmediates bool
}

func (g *Device) TryCreatePipelineLayout(descriptor *PipelineLayoutDescriptor) (*PipelineLayout, error) {
	defer runtime.KeepAlive(g)
	defer runtime.KeepAlive(descriptor)

	var desc C.WGPUPipelineLayoutDescriptor

	if descriptor != nil {
		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		bindGroupLayoutCount := len(descriptor.BindGroupLayouts)
		if bindGroupLayoutCount > 0 {
			bindGroupLayouts, bindGroupLayoutsSlice := callocSlice[C.WGPUBindGroupLayout](bindGroupLayoutCount)
			defer free(bindGroupLayouts)

			for i, v := range descriptor.BindGroupLayouts {
				bindGroupLayoutsSlice[i] = v.use().ref
			}

			desc.bindGroupLayoutCount = C.size_t(bindGroupLayoutCount)
			desc.bindGroupLayouts = bindGroupLayouts
		}

		if descriptor.EnableImmediates {
			desc.immediateSize = 4
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreatePipelineLayout(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		&desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuPipelineLayoutRelease(ref)
		return nil, err
	}

	return newPipelineLayout(ref), nil
}

func (g *Device) TryCreateQuerySet(descriptor *QuerySetDescriptor) (*QuerySet, error) {
	defer runtime.KeepAlive(g)

	var desc C.WGPUQuerySetDescriptor

	if descriptor != nil {
		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		desc._type = C.WGPUQueryType(descriptor.Type)
		desc.count = C.uint32_t(descriptor.Count)

		if descriptor.Type == QueryType(NativeQueryTypePipelineStatistics) {
			names, namesSlice := callocSlice[C.WGPUPipelineStatisticName](len(descriptor.PipelineStatistics))
			defer free(names)
			for idx, name := range descriptor.PipelineStatistics {
				namesSlice[idx] = C.WGPUPipelineStatisticName(name)
			}

			extras := callocOne[C.WGPUQuerySetDescriptorExtras]()
			defer free(extras)
			extras.chain.sType = C.WGPUSType_QuerySetDescriptorExtras
			extras.pipelineStatistics = names
			extras.pipelineStatisticCount = C.size_t(len(namesSlice))

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(extras))
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreateQuerySet(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		&desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuQuerySetRelease(ref)
		return nil, err
	}

	return newQuerySet(ref), nil
}

func (g *Device) TryCreateRenderBundleEncoder(descriptor *RenderBundleEncoderDescriptor) (*RenderBundleEncoder, error) {
	defer runtime.KeepAlive(g)

	var desc C.WGPURenderBundleEncoderDescriptor

	if descriptor != nil {
		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		colorFormatCount := len(descriptor.ColorFormats)
		if colorFormatCount > 0 {
			colorFormats, colorFormatsSlice := callocSlice[C.WGPUTextureFormat](colorFormatCount)
			defer free(colorFormats)

			for idx, format := range descriptor.ColorFormats {
				colorFormatsSlice[idx] = C.WGPUTextureFormat(format)
			}

			desc.colorFormatCount = C.size_t(colorFormatCount)
			desc.colorFormats = colorFormats
		}

		desc.depthStencilFormat = C.WGPUTextureFormat(descriptor.DepthStencilFormat)
		desc.sampleCount = C.uint32_t(cmp.Or(descriptor.SampleCount, 1))
		desc.depthReadOnly = cBool(descriptor.DepthReadOnly)
		desc.stencilReadOnly = cBool(descriptor.StencilReadOnly)
	}

	ref := C.wgpuDeviceCreateRenderBundleEncoder(g.use().ref, &desc)

	return newRenderBundleEncoder(ref), nil
}

type BlendComponent struct {
	Operation BlendOperation
	SrcFactor BlendFactor
	DstFactor BlendFactor
}

type BlendState struct {
	Color BlendComponent
	Alpha BlendComponent
}

type ColorTargetState struct {
	Format    TextureFormat
	Blend     *BlendState
	WriteMask ColorWriteMask
}

type FragmentState struct {
	Module *ShaderModule
	// EntryPoint can be empty if the module has only one entry point for the stage.
	EntryPoint string
	Targets    []ColorTargetState
}

type VertexAttribute struct {
	Format         VertexFormat
	Offset         uint64
	ShaderLocation uint32
}

type VertexBufferLayout struct {
	ArrayStride uint64
	StepMode    VertexStepMode
	Attributes  []VertexAttribute
}

type VertexState struct {
	Module *ShaderModule
	// EntryPoint can be empty if the module has only one entry point for the stage.
	EntryPoint string
	Buffers    []VertexBufferLayout
}

type PrimitiveState struct {
	Topology         PrimitiveTopology
	StripIndexFormat IndexFormat
	FrontFace        FrontFace
	CullMode         CullMode
}

type StencilFaceState struct {
	Compare     CompareFunction
	FailOp      StencilOperation
	DepthFailOp StencilOperation
	PassOp      StencilOperation
}

type DepthStencilState struct {
	Format TextureFormat
	// DepthWriteEnabled treats OptionalBoolUndefined as false.
	DepthWriteEnabled   OptionalBool
	DepthCompare        CompareFunction
	StencilFront        StencilFaceState
	StencilBack         StencilFaceState
	StencilReadMask     uint32
	StencilWriteMask    uint32
	DepthBias           int32
	DepthBiasSlopeScale float32
	DepthBiasClamp      float32
}

type MultisampleState struct {
	// Count defaults to 1 if it is 0.
	Count                  uint32
	Mask                   uint32
	AlphaToCoverageEnabled bool
}

func (g *Device) TryCreateRenderPipeline(descriptor *RenderPipelineDescriptor) (*RenderPipeline, error) {
	defer runtime.KeepAlive(g)
	defer runtime.KeepAlive(descriptor)

	var desc C.WGPURenderPipelineDescriptor

	if descriptor != nil {
		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		if descriptor.Layout != nil {
			desc.layout = descriptor.Layout.use().ref
		}

		// vertex
		{
			vertex := descriptor.Vertex

			var vert C.WGPUVertexState

			if vertex.Module != nil {
				vert.module = vertex.Module.use().ref
			}

			// without data this length means that the entry point is not set
			vert.entryPoint.length = C.WGPU_STRLEN
			if vertex.EntryPoint != "" {
				entryPoint := C.CString(vertex.EntryPoint)
				defer free(entryPoint)

				vert.entryPoint.data = entryPoint
			}

			bufferCount := len(vertex.Buffers)
			if bufferCount > 0 {
				buffers, buffersSlice := callocSlice[C.WGPUVertexBufferLayout](bufferCount)
				defer free(buffers)

				for i, v := range vertex.Buffers {
					buffer := C.WGPUVertexBufferLayout{
						arrayStride: C.uint64_t(v.ArrayStride),
						stepMode:    C.WGPUVertexStepMode(v.StepMode),
					}

					attributeCount := len(v.Attributes)
					if attributeCount > 0 {
						attributes, attributesSlice := callocSlice[C.WGPUVertexAttribute](attributeCount)
						defer free(attributes)

						for j, attribute := range v.Attributes {
							attributesSlice[j] = C.WGPUVertexAttribute{
								format:         C.WGPUVertexFormat(attribute.Format),
								offset:         C.uint64_t(attribute.Offset),
								shaderLocation: C.uint32_t(attribute.ShaderLocation),
							}
						}

						buffer.attributeCount = C.size_t(attributeCount)
						buffer.attributes = attributes
					}

					buffersSlice[i] = buffer
				}

				vert.bufferCount = C.size_t(bufferCount)
				vert.buffers = buffers
			}

			desc.vertex = vert
		}

		desc.primitive = C.WGPUPrimitiveState{
			topology:         C.WGPUPrimitiveTopology(descriptor.Primitive.Topology),
			stripIndexFormat: C.WGPUIndexFormat(descriptor.Primitive.StripIndexFormat),
			frontFace:        C.WGPUFrontFace(descriptor.Primitive.FrontFace),
			cullMode:         C.WGPUCullMode(descriptor.Primitive.CullMode),
		}

		if descriptor.DepthStencil != nil {
			depthStencil := descriptor.DepthStencil

			ds := callocOne[C.WGPUDepthStencilState]()
			defer free(ds)

			ds.nextInChain = nil
			ds.format = C.WGPUTextureFormat(depthStencil.Format)
			if depthStencil.DepthWriteEnabled == OptionalBoolTrue {
				ds.depthWriteEnabled = C.WGPUOptionalBool_True
			}
			ds.depthCompare = C.WGPUCompareFunction(depthStencil.DepthCompare)
			ds.stencilFront = C.WGPUStencilFaceState{
				compare:     C.WGPUCompareFunction(depthStencil.StencilFront.Compare),
				failOp:      C.WGPUStencilOperation(depthStencil.StencilFront.FailOp),
				depthFailOp: C.WGPUStencilOperation(depthStencil.StencilFront.DepthFailOp),
				passOp:      C.WGPUStencilOperation(depthStencil.StencilFront.PassOp),
			}
			ds.stencilBack = C.WGPUStencilFaceState{
				compare:     C.WGPUCompareFunction(depthStencil.StencilBack.Compare),
				failOp:      C.WGPUStencilOperation(depthStencil.StencilBack.FailOp),
				depthFailOp: C.WGPUStencilOperation(depthStencil.StencilBack.DepthFailOp),
				passOp:      C.WGPUStencilOperation(depthStencil.StencilBack.PassOp),
			}
			ds.stencilReadMask = C.uint32_t(depthStencil.StencilReadMask)
			ds.stencilWriteMask = C.uint32_t(depthStencil.StencilWriteMask)
			ds.depthBias = C.int32_t(depthStencil.DepthBias)
			ds.depthBiasSlopeScale = C.float(depthStencil.DepthBiasSlopeScale)
			ds.depthBiasClamp = C.float(depthStencil.DepthBiasClamp)

			desc.depthStencil = ds
		}

		desc.multisample = C.WGPUMultisampleState{
			count:                  C.uint32_t(cmp.Or(descriptor.Multisample.Count, 1)),
			mask:                   C.uint32_t(descriptor.Multisample.Mask),
			alphaToCoverageEnabled: cBool(descriptor.Multisample.AlphaToCoverageEnabled),
		}

		if descriptor.Fragment != nil {
			fragment := descriptor.Fragment

			frag := callocOne[C.WGPUFragmentState]()
			defer free(frag)

			frag.nextInChain = nil
			// without data this length means that the entry point is not set
			frag.entryPoint.length = C.WGPU_STRLEN
			if fragment.EntryPoint != "" {
				entryPoint := C.CString(fragment.EntryPoint)
				defer free(entryPoint)

				frag.entryPoint.data = entryPoint
			}

			if fragment.Module != nil {
				frag.module = fragment.Module.use().ref
			}

			targetCount := len(fragment.Targets)
			if targetCount > 0 {
				targets, targetsSlice := callocSlice[C.WGPUColorTargetState](targetCount)
				defer free(targets)

				for i, v := range fragment.Targets {
					target := C.WGPUColorTargetState{
						format:    C.WGPUTextureFormat(v.Format),
						writeMask: C.WGPUColorWriteMask(v.WriteMask),
					}

					if v.Blend != nil {
						blend := callocOne[C.WGPUBlendState]()
						defer free(blend)

						blend.color = C.WGPUBlendComponent{
							operation: C.WGPUBlendOperation(v.Blend.Color.Operation),
							srcFactor: C.WGPUBlendFactor(v.Blend.Color.SrcFactor),
							dstFactor: C.WGPUBlendFactor(v.Blend.Color.DstFactor),
						}
						blend.alpha = C.WGPUBlendComponent{
							operation: C.WGPUBlendOperation(v.Blend.Alpha.Operation),
							srcFactor: C.WGPUBlendFactor(v.Blend.Alpha.SrcFactor),
							dstFactor: C.WGPUBlendFactor(v.Blend.Alpha.DstFactor),
						}

						target.blend = blend
					}

					targetsSlice[i] = target
				}

				frag.targetCount = C.size_t(targetCount)
				frag.targets = targets
			} else {
				frag.targetCount = 0
				frag.targets = nil
			}
			frag.constantCount = 0 // note: crashes on linux arm64 without setting this to 0
			frag.constants = nil   // even though wgpu doesn't even support it.

			desc.fragment = frag
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreateRenderPipeline(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		&desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuRenderPipelineRelease(ref)
		return nil, err
	}

	return newRenderPipeline(ref), nil
}

func (g *Device) TryCreateSampler(descriptor *SamplerDescriptor) (*Sampler, error) {
	defer runtime.KeepAlive(g)

	var desc *C.WGPUSamplerDescriptor

	if descriptor != nil {
		desc = &C.WGPUSamplerDescriptor{
			addressModeU:  C.WGPUAddressMode(descriptor.AddressModeU),
			addressModeV:  C.WGPUAddressMode(descriptor.AddressModeV),
			addressModeW:  C.WGPUAddressMode(descriptor.AddressModeW),
			magFilter:     C.WGPUFilterMode(descriptor.MagFilter),
			minFilter:     C.WGPUFilterMode(descriptor.MinFilter),
			mipmapFilter:  C.WGPUMipmapFilterMode(descriptor.MipmapFilter),
			lodMinClamp:   C.float(descriptor.LodMinClamp),
			lodMaxClamp:   C.float(descriptor.LodMaxClamp),
			compare:       C.WGPUCompareFunction(descriptor.Compare),
			maxAnisotropy: C.uint16_t(cmp.Or(descriptor.MaxAnisotropy, 1)),
		}

		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreateSampler(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuSamplerRelease(ref)
		return nil, err
	}

	return newSampler(ref), nil
}

type ShaderSourceGLSL struct {
	Code        string
	Defines     map[string]string
	ShaderStage ShaderStage
}

type ShaderModuleDescriptor struct {
	Label       string
	SPIRVSource *ShaderSourceSPIRV
	WGSLSource  *ShaderSourceWGSL
	GLSLSource  *ShaderSourceGLSL
}

func (g *Device) TryCreateShaderModule(descriptor *ShaderModuleDescriptor) (*ShaderModule, error) {
	defer runtime.KeepAlive(g)

	var desc C.WGPUShaderModuleDescriptor

	if descriptor != nil {
		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		switch {
		case descriptor.SPIRVSource != nil:
			spirv := callocOne[C.WGPUShaderSourceSPIRV]()
			defer free(spirv)

			codeSize := len(descriptor.SPIRVSource.Code)
			if codeSize > 0 {
				code := C.CBytes(descriptor.SPIRVSource.Code)
				defer C.free(code)

				// the size is in 32-bit words
				spirv.codeSize = C.uint32_t(codeSize / 4)
				spirv.code = (*C.uint32_t)(code)
			} else {
				spirv.code = nil
				spirv.codeSize = 0
			}

			spirv.chain.next = nil
			spirv.chain.sType = C.WGPUSType_ShaderSourceSPIRV

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(spirv))

		case descriptor.WGSLSource != nil:
			wgsl := callocOne[C.WGPUShaderSourceWGSL]()
			defer free(wgsl)

			if descriptor.WGSLSource.Code != "" {
				code := C.CString(descriptor.WGSLSource.Code)
				defer free(code)

				wgsl.code.data = code
				wgsl.code.length = C.WGPU_STRLEN
			} else {
				wgsl.code.data = nil
				wgsl.code.length = 0
			}

			wgsl.chain.next = nil
			wgsl.chain.sType = C.WGPUSType_ShaderSourceWGSL

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(wgsl))

		case descriptor.GLSLSource != nil:
			glsl := callocOne[C.WGPUShaderSourceGLSL]()
			defer free(glsl)

			if descriptor.GLSLSource.Code != "" {
				code := C.CString(descriptor.GLSLSource.Code)
				defer free(code)

				glsl.code.data = code
				glsl.code.length = C.WGPU_STRLEN
			} else {
				glsl.code.data = nil
				glsl.code.length = 0
			}

			defineCount := len(descriptor.GLSLSource.Defines)
			if defineCount > 0 {
				shaderDefines, shaderDefinesSlice := callocSlice[C.WGPUShaderDefine](defineCount)
				defer free(shaderDefines)
				index := 0

				for name, value := range descriptor.GLSLSource.Defines {
					namePtr := C.CString(name)
					defer free(namePtr)
					valuePtr := C.CString(value)
					defer free(valuePtr)

					shaderDefinesSlice[index] = C.WGPUShaderDefine{
						name:  C.WGPUStringView{data: namePtr, length: C.WGPU_STRLEN},
						value: C.WGPUStringView{data: valuePtr, length: C.WGPU_STRLEN},
					}
					index++
				}

				glsl.defineCount = C.uint32_t(defineCount)
				glsl.defines = shaderDefines
			} else {
				glsl.defineCount = 0
				glsl.defines = nil
			}

			glsl.stage = C.WGPUShaderStage(descriptor.GLSLSource.ShaderStage)
			glsl.chain.next = nil
			glsl.chain.sType = C.WGPUSType_ShaderSourceGLSL

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(glsl))
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreateShaderModule(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		&desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuShaderModuleRelease(ref)
		return nil, err
	}

	return newShaderModule(ref), nil
}

func (g *Device) TryCreateTexture(descriptor *TextureDescriptor) (*Texture, error) {
	defer runtime.KeepAlive(g)

	var desc C.WGPUTextureDescriptor

	if descriptor != nil {
		desc = C.WGPUTextureDescriptor{
			usage:     C.WGPUTextureUsage(descriptor.Usage),
			dimension: C.WGPUTextureDimension(descriptor.Dimension),
			size: C.WGPUExtent3D{
				width:              C.uint32_t(descriptor.Size.Width),
				height:             C.uint32_t(cmp.Or(descriptor.Size.Height, 1)),
				depthOrArrayLayers: C.uint32_t(cmp.Or(descriptor.Size.DepthOrArrayLayers, 1)),
			},
			format:        C.WGPUTextureFormat(descriptor.Format),
			mipLevelCount: C.uint32_t(cmp.Or(descriptor.MipLevelCount, 1)),
			sampleCount:   C.uint32_t(cmp.Or(descriptor.SampleCount, 1)),
		}

		if len(descriptor.ViewFormats) > 0 {
			viewsCount := len(descriptor.ViewFormats)

			entries, formatsSlice := callocSlice[C.WGPUTextureFormat](viewsCount)
			defer free(entries)
			for idx, format := range descriptor.ViewFormats {
				formatsSlice[idx] = C.WGPUTextureFormat(format)
			}

			desc.viewFormats = entries
			desc.viewFormatCount = C.size_t(viewsCount)
		}

		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuDeviceCreateTexture(
		g.use().ref,
		errh.ToPointer(),
		g.use().ref,
		&desc,
	)
	if err := errh.ToError(); err != nil {
		C.wgpuTextureRelease(ref)
		return nil, err
	}

	return newTexture(ref, g.addRef()), nil
}

func (g *Device) GetFeatures() []FeatureName {
	defer runtime.KeepAlive(g)

	supported := callocOne[C.WGPUSupportedFeatures]()
	defer free(supported)

	C.wgpuDeviceGetFeatures(g.use().ref, supported)
	return takeFeatures(supported)
}

func (g *Device) GetLimits() Limits {
	defer runtime.KeepAlive(g)

	var limits C.WGPULimits

	nativeLimits := newNativeLimitsChain()
	defer free(nativeLimits)
	limits.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(nativeLimits))

	C.wgpuDeviceGetLimits(g.use().ref, &limits)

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

func (g *Device) GetQueue() *Queue {
	defer runtime.KeepAlive(g)

	ref := C.wgpuDeviceGetQueue(g.use().ref)
	return newQueue(ref, g.addRef())
}

func (g *Device) HasFeature(feature FeatureName) bool {
	defer runtime.KeepAlive(g)

	hasFeature := C.wgpuDeviceHasFeature(g.use().ref, C.WGPUFeatureName(feature))
	return goBool(hasFeature)
}

func (g *Device) Poll(wait bool, submissionIndex *uint64) (queueEmpty bool) {
	defer runtime.KeepAlive(g)

	return goBool(C.wgpuDevicePoll(g.use().ref, cBool(wait), (*C.WGPUSubmissionIndex)(submissionIndex)))
}
