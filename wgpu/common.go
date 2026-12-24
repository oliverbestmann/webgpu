package wgpu

import (
	"strconv"
)

//go:generate sh -ec "cd ../cmd/enums && go run . -i ../../wgpu/lib/linux/arm64/ -o ../../wgpu/gen_enums.go -pkg wgpu"
//go:generate go run ../cmd/refcount Adapter BindGroup BindGroupLayout CommandBuffer ComputePipeline Device Instance PipelineLayout QuerySet RenderBundle RenderBundleEncoder RenderPipeline Sampler ShaderModule TextureView +Queue +Buffer +CommandEncoder +Texture +ComputePassEncoder +RenderPassEncoder +Surface
//go:generate sh -ec "cd .. && go run ./cmd/wrappers"
//go:generate sh -ec "cd .. && go run ./cmd/cgohints -i wgpu"

// This file contains common types and constants

const (
	ArrayLayerCountUndefined        = 0xffffffff
	CopyStrideUndefined             = 0xffffffff
	LimitU32Undefined        uint32 = 0xffffffff
	LimitU64Undefined        uint64 = 0xffffffffffffffff
	MipLevelCountUndefined          = 0xffffffff
	QuerySetIndexUndefined   uint32 = 0xffffffff
	WholeMapSize                    = ^uint(0)
	WholeSize                       = 0xffffffffffffffff
)

type Version uint32

func (v Version) String() string {
	return "0x" + strconv.FormatUint(uint64(v), 16)
}

// Limits of an adapter or device. In DeviceDescriptor.RequiredLimits a limit that is 0
// or undefined (LimitU32Undefined, LimitU64Undefined) requests the default.
type Limits struct {
	MaxTextureDimension1D                     uint32
	MaxTextureDimension2D                     uint32
	MaxTextureDimension3D                     uint32
	MaxTextureArrayLayers                     uint32
	MaxBindGroups                             uint32
	MaxBindingsPerBindGroup                   uint32
	MaxDynamicUniformBuffersPerPipelineLayout uint32
	MaxDynamicStorageBuffersPerPipelineLayout uint32
	MaxSampledTexturesPerShaderStage          uint32
	MaxSamplersPerShaderStage                 uint32
	MaxStorageBuffersPerShaderStage           uint32
	MaxStorageTexturesPerShaderStage          uint32
	MaxUniformBuffersPerShaderStage           uint32
	MaxUniformBufferBindingSize               uint64
	MaxStorageBufferBindingSize               uint64
	MinUniformBufferOffsetAlignment           uint32
	MinStorageBufferOffsetAlignment           uint32
	MaxVertexBuffers                          uint32
	MaxBufferSize                             uint64
	MaxVertexAttributes                       uint32
	MaxVertexBufferArrayStride                uint32
	MaxInterStageShaderComponents             uint32
	MaxInterStageShaderVariables              uint32
	MaxColorAttachments                       uint32
	MaxColorAttachmentBytesPerSample          uint32
	MaxComputeWorkgroupStorageSize            uint32
	MaxComputeInvocationsPerWorkgroup         uint32
	MaxComputeWorkgroupSizeX                  uint32
	MaxComputeWorkgroupSizeY                  uint32
	MaxComputeWorkgroupSizeZ                  uint32
	MaxComputeWorkgroupsPerDimension          uint32

	MaxImmediateSize uint32

	// wgpu-native extensions (WGPUNativeLimits).
	MaxNonSamplerBindings                        uint32
	MaxBindingArrayElementsPerShaderStage        uint32
	MaxBindingArraySamplerElementsPerShaderStage uint32
}

// Color as described:
// https://gpuweb.github.io/gpuweb/#typedefdef-gpucolor
type Color struct {
	R, G, B, A float64
}

type Origin3D struct {
	X, Y, Z uint32
}

// SurfaceConfiguration corresponding to GPUCanvasConfiguration:
// https://gpuweb.github.io/gpuweb/#dictdef-gpucanvasconfiguration
type SurfaceConfiguration struct {
	// Usage defaults to TextureUsageRenderAttachment if it is 0.
	Usage                      TextureUsage
	Format                     TextureFormat
	Width                      uint32
	Height                     uint32
	PresentMode                PresentMode
	AlphaMode                  CompositeAlphaMode
	ViewFormats                []TextureFormat
	DesiredMaximumFrameLatency uint32
}

type TexelCopyTextureInfo struct {
	Texture  *Texture
	MipLevel uint32
	Origin   Origin3D
	Aspect   TextureAspect
}

type TexelCopyBufferLayout struct {
	Offset uint64
	// BytesPerRow is not set if it is 0 or CopyStrideUndefined.
	// It is required to copy more than one row.
	BytesPerRow uint32
	// RowsPerImage is not set if it is 0 or CopyStrideUndefined.
	// It is required to copy more than one layer.
	RowsPerImage uint32
}

type Extent3D struct {
	Width              uint32
	Height             uint32
	DepthOrArrayLayers uint32
}

type InstanceDescriptor struct {
	Backends           InstanceBackend
	Dx12ShaderCompiler Dx12Compiler
	DxcPath            string
}

type InstanceEnumerateAdapterOptons struct {
	Backends InstanceBackend
}

// RequestAdapterOptions as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpurequestadapteroptions
type RequestAdapterOptions struct {
	CompatibleSurface    *Surface
	PowerPreference      PowerPreference
	ForceFallbackAdapter bool
	BackendType          BackendType
}

type SurfaceCapabilities struct {
	Formats      []TextureFormat
	PresentModes []PresentMode
	AlphaModes   []CompositeAlphaMode
}

type ShaderSourceWGSL struct {
	Code string
}

type ShaderSourceSPIRV struct {
	Code []byte
}

type DeviceDescriptor struct {
	Label              string
	RequiredFeatures   []FeatureName
	RequiredLimits     *Limits
	DeviceLostCallback DeviceLostCallback
	TracePath          string
}

type DeviceLostCallback func(reason DeviceLostReason, message string)

// TextureDescriptor as described:
// https://gpuweb.github.io/gpuweb/#gputexturedescriptor
//
// Size.Height, Size.DepthOrArrayLayers, MipLevelCount and SampleCount default to 1 if they are 0.
type TextureDescriptor struct {
	Label         string
	Usage         TextureUsage
	Dimension     TextureDimension
	Size          Extent3D
	Format        TextureFormat
	MipLevelCount uint32
	SampleCount   uint32
	ViewFormats   []TextureFormat
}

// BufferDescriptor as described:
// https://gpuweb.github.io/gpuweb/#gpubufferdescriptor
type BufferDescriptor struct {
	Label            string
	Usage            BufferUsage
	Size             uint64
	MappedAtCreation bool
}

type BufferInitDescriptor struct {
	Label    string
	Contents []byte
	Usage    BufferUsage
}

type BufferMapCallback func(MapAsyncStatus)

type QueueWorkDoneCallback func(QueueWorkDoneStatus)

type QuerySetDescriptor struct {
	Label string
	Type  QueryType
	Count uint32
	// PipelineStatistics are the values to query if Type is
	// QueryType(NativeQueryTypePipelineStatistics). Not supported in the browser.
	PipelineStatistics []PipelineStatisticName
}

// PassTimestampWrites as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpurenderpasstimestampwrites
//
// Set either write index to QuerySetIndexUndefined to skip that boundary.
type PassTimestampWrites struct {
	QuerySet                  *QuerySet
	BeginningOfPassWriteIndex uint32
	EndOfPassWriteIndex       uint32
}

// RenderPassDescriptor as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpurenderpassdescriptor
type RenderPassDescriptor struct {
	Label                  string
	ColorAttachments       []RenderPassColorAttachment
	DepthStencilAttachment *RenderPassDepthStencilAttachment
	TimestampWrites        *PassTimestampWrites

	// unused in wgpu
	// 	OcclusionQuerySet      QuerySet
}

type RenderPassDepthStencilAttachment struct {
	View              *TextureView
	DepthLoadOp       LoadOp
	DepthStoreOp      StoreOp
	DepthClearValue   float32
	DepthReadOnly     bool
	StencilLoadOp     LoadOp
	StencilStoreOp    StoreOp
	StencilClearValue uint32
	StencilReadOnly   bool
}

// RenderPassColorAttachment as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpurenderpasscolorattachment
type RenderPassColorAttachment struct {
	View          *TextureView
	ResolveTarget *TextureView
	LoadOp        LoadOp
	StoreOp       StoreOp
	ClearValue    Color
}

// RenderPipelineDescriptor as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpurenderpipelinedescriptor
type RenderPipelineDescriptor struct {
	Label        string
	Layout       *PipelineLayout
	Vertex       VertexState
	Primitive    PrimitiveState
	DepthStencil *DepthStencilState
	Multisample  MultisampleState
	Fragment     *FragmentState
}

type RenderBundleEncoderDescriptor struct {
	Label              string
	ColorFormats       []TextureFormat
	DepthStencilFormat TextureFormat
	// SampleCount defaults to 1 if it is 0.
	SampleCount     uint32
	DepthReadOnly   bool
	StencilReadOnly bool
}

type RenderBundleDescriptor struct {
	Label string
}

type CommandEncoderDescriptor struct {
	Label string
}

type TextureViewDescriptor struct {
	Label        string
	Format       TextureFormat
	Dimension    TextureViewDimension
	BaseMipLevel uint32
	// MipLevelCount defaults to all levels from BaseMipLevel on if it is 0
	// or MipLevelCountUndefined.
	MipLevelCount  uint32
	BaseArrayLayer uint32
	// ArrayLayerCount defaults to the number of layers that fits the dimension of the
	// view if it is 0 or ArrayLayerCountUndefined: 1 for 1D, 2D and 3D, 6 for cube, and
	// all layers from BaseArrayLayer on for 2D array and cube array.
	ArrayLayerCount uint32
	Aspect          TextureAspect
}

type CommandBufferDescriptor struct {
	Label string
}

type SubmissionIndex uint64

type TexelCopyBufferInfo struct {
	Layout TexelCopyBufferLayout
	Buffer *Buffer
}

type AdapterInfo struct {
	Vendor       string
	Architecture string
	Device       string
	Description  string
	AdapterType  AdapterType
	BackendType  BackendType
	VendorId     uint32
	DeviceId     uint32
}

type SamplerDescriptor struct {
	Label        string
	AddressModeU AddressMode
	AddressModeV AddressMode
	AddressModeW AddressMode
	MagFilter    FilterMode
	MinFilter    FilterMode
	MipmapFilter MipmapFilterMode
	LodMinClamp  float32
	// LodMaxClamp has no default: 0 allows only the first mip level. WebGPU's own default is 32.
	LodMaxClamp float32
	Compare     CompareFunction
	// MaxAnisotropy defaults to 1 if it is 0.
	MaxAnisotropy uint16
}

// BindGroupLayoutDescriptor as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpubindgrouplayoutdescriptor
type BindGroupLayoutDescriptor struct {
	Label   string
	Entries []BindGroupLayoutEntry
}

// BindGroupDescriptor as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpubindgroupdescriptor
type BindGroupDescriptor struct {
	Label   string
	Layout  *BindGroupLayout
	Entries []BindGroupEntry
}

// BindGroupEntry as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpubindgroupentry
type BindGroupEntry struct {
	Binding uint32
	Buffer  *Buffer
	Offset  uint64
	// Size defaults to the rest of the buffer from Offset on if it is 0 or WholeSize.
	Size        uint64
	Sampler     *Sampler
	TextureView *TextureView
}

// ProgrammableStageDescriptor as described:
// https://gpuweb.github.io/gpuweb/#gpuprogrammablestage
type ProgrammableStageDescriptor struct {
	Module *ShaderModule
	// EntryPoint can be empty if the module has only one entry point for the stage.
	EntryPoint string
}

type SurfaceTexture struct {
	// Texture might not be set depending on Status
	Texture *Texture

	// Status of the texture returned
	Status SurfaceGetCurrentTextureStatus
}

func (s *SurfaceTexture) IsStatusSuccess() bool {
	return s.Status == SurfaceGetCurrentTextureStatusSuccessOptimal ||
		s.Status == SurfaceGetCurrentTextureStatusSuccessSuboptimal
}

func (s *SurfaceTexture) Get() (nextTexture *Texture, success bool) {
	return s.Texture, s.IsStatusSuccess()
}
