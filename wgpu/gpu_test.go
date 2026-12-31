//go:build !js

package wgpu

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// newTestDevice returns a device on the fallback adapter. Everything is
// released when the test ends.
func newTestDevice(t testing.TB) (*Device, *Queue) {
	t.Helper()

	instance := CreateInstance(nil)
	t.Cleanup(instance.Release)

	return newTestDeviceOf(t, instance)
}

func newTestDeviceOf(t testing.TB, instance *Instance) (*Device, *Queue) {
	t.Helper()

	return newTestDeviceWith(t, instance, nil)
}

func newTestDeviceWith(t testing.TB, instance *Instance, descriptor *DeviceDescriptor) (*Device, *Queue) {
	t.Helper()

	adapter, err := instance.RequestAdapter(&RequestAdapterOptions{
		ForceFallbackAdapter: forceFallbackAdapter,
	})
	require.NoError(t, err)
	t.Cleanup(adapter.Release)

	if descriptor != nil {
		for _, feature := range descriptor.RequiredFeatures {
			if !adapter.HasFeature(feature) {
				t.Skipf("adapter does not support %s", feature)
			}
		}
	}

	device, err := adapter.RequestDevice(descriptor)
	require.NoError(t, err)
	t.Cleanup(device.Release)

	queue := device.GetQueue()
	t.Cleanup(queue.Release)

	return device, queue
}

// readBuffer copies src to a mappable buffer and returns its content.
func readBuffer(t testing.TB, device *Device, queue *Queue, src *Buffer) []byte {
	t.Helper()

	size := src.GetSize()
	staging := device.CreateBuffer(&BufferDescriptor{
		Size:  size,
		Usage: BufferUsageMapRead | BufferUsageCopyDst,
	})
	defer staging.Release()

	encoder := device.CreateCommandEncoder(nil)
	defer encoder.Release()
	encoder.CopyBufferToBuffer(src, 0, staging, 0, size)
	commands := encoder.Finish(nil)
	defer commands.Release()
	queue.Submit(commands)

	return mapRead(t, device, staging)
}

// mapRead maps a MapRead buffer and returns a copy of its content.
func mapRead(t testing.TB, device *Device, buffer *Buffer) []byte {
	t.Helper()

	var status MapAsyncStatus
	err := buffer.TryMapAsync(MapModeRead, 0, buffer.GetSize(), func(s MapAsyncStatus) { status = s })
	require.NoError(t, err)
	device.Poll(true, nil)
	require.Equal(t, MapAsyncStatusSuccess, status)

	data := append([]byte(nil), buffer.GetMappedRange(0, WholeMapSize)...)
	require.NoError(t, buffer.TryUnmap())
	return data
}

func TestBufferRoundTrip(t *testing.T) {
	device, queue := newTestDevice(t)

	src := device.CreateBufferInit(&BufferInitDescriptor{
		Contents: ToBytes([]uint32{1, 2, 3, 4, 5, 6, 7, 8}),
		Usage:    BufferUsageCopySrc | BufferUsageCopyDst,
	})
	defer src.Release()

	require.EqualValues(t, 32, src.GetSize())
	require.Equal(t, BufferUsageCopySrc|BufferUsageCopyDst, src.GetUsage())

	queue.WriteBuffer(src, 8, ToBytes([]uint32{30, 40}))

	require.Equal(t, []uint32{1, 2, 30, 40, 5, 6, 7, 8}, FromBytes[uint32](readBuffer(t, device, queue, src)))
}

func TestMapAsyncOfReleasedBufferIsAborted(t *testing.T) {
	device, _ := newTestDevice(t)

	buffer := device.CreateBuffer(&BufferDescriptor{Size: 64, Usage: BufferUsageMapRead | BufferUsageCopyDst})

	var statuses []MapAsyncStatus
	buffer.MapAsync(MapModeRead, 0, 64, func(s MapAsyncStatus) { statuses = append(statuses, s) })
	buffer.Release()
	device.Poll(true, nil)

	require.Equal(t, []MapAsyncStatus{MapAsyncStatusAborted}, statuses)
}

func TestBufferMappedRangeWithOffset(t *testing.T) {
	device, _ := newTestDevice(t)

	buffer := device.CreateBuffer(&BufferDescriptor{
		Size:             16,
		Usage:            BufferUsageMapWrite | BufferUsageCopySrc,
		MappedAtCreation: true,
	})
	defer buffer.Release()

	copy(buffer.GetMappedRange(0, 16), ToBytes([]uint32{1, 2, 3, 4}))
	tail := buffer.GetMappedRange(8, WholeMapSize)
	require.Equal(t, []uint32{3, 4}, FromBytes[uint32](tail))
	require.NoError(t, buffer.TryUnmap())
}

func TestBufferEmptyMappedRangeIsNil(t *testing.T) {
	device, _ := newTestDevice(t)

	buffer := device.CreateBuffer(&BufferDescriptor{
		Size:             0,
		Usage:            BufferUsageMapWrite | BufferUsageCopySrc,
		MappedAtCreation: true,
	})
	defer buffer.Release()

	// a non-nil slice would carry wgpu-core's dangling pointer (0x1)
	require.Nil(t, buffer.GetMappedRange(0, WholeMapSize))
	require.NoError(t, buffer.TryUnmap())
}

const doubleShader = `
@group(0) @binding(0) var<storage, read_write> values: array<u32>;

@compute @workgroup_size(1)
fn main(@builtin(global_invocation_id) id: vec3<u32>) {
	values[id.x] = values[id.x] * 2u;
}
`

func TestComputeDoublesValues(t *testing.T) {
	device, queue := newTestDevice(t)

	shader := device.CreateShaderModule(&ShaderModuleDescriptor{
		WGSLSource: &ShaderSourceWGSL{Code: doubleShader},
	})
	defer shader.Release()

	bindGroupLayout := device.CreateBindGroupLayout(&BindGroupLayoutDescriptor{
		Entries: []BindGroupLayoutEntry{{
			Binding:    0,
			Visibility: ShaderStageCompute,
			Buffer:     BufferBindingLayout{Type: BufferBindingTypeStorage},
		}},
	})
	defer bindGroupLayout.Release()

	pipelineLayout := device.CreatePipelineLayout(&PipelineLayoutDescriptor{
		BindGroupLayouts: []*BindGroupLayout{bindGroupLayout},
	})
	defer pipelineLayout.Release()

	pipeline := device.CreateComputePipeline(&ComputePipelineDescriptor{
		Layout:  pipelineLayout,
		Compute: ProgrammableStageDescriptor{Module: shader},
	})
	defer pipeline.Release()

	values := device.CreateBufferInit(&BufferInitDescriptor{
		Contents: ToBytes([]uint32{1, 2, 3, 4}),
		Usage:    BufferUsageStorage | BufferUsageCopySrc,
	})
	defer values.Release()

	bindGroup := device.CreateBindGroup(&BindGroupDescriptor{
		Layout:  bindGroupLayout,
		Entries: []BindGroupEntry{{Binding: 0, Buffer: values}},
	})
	defer bindGroup.Release()

	encoder := device.CreateCommandEncoder(nil)
	defer encoder.Release()

	pass := encoder.BeginComputePass(nil)
	pass.SetPipeline(pipeline)
	pass.SetBindGroup(0, bindGroup, nil)
	pass.DispatchWorkgroups(4, 1, 1)
	pass.End()
	pass.Release()

	commands := encoder.Finish(nil)
	defer commands.Release()
	queue.Submit(commands)

	require.Equal(t, []uint32{2, 4, 6, 8}, FromBytes[uint32](readBuffer(t, device, queue, values)))
}

const quadShader = `
@group(0) @binding(0) var<uniform> color: vec4f;

@vertex
fn vs(@location(0) pos: vec2f) -> @builtin(position) vec4f {
	return vec4f(pos, 0.0, 1.0);
}

@fragment
fn fs() -> @location(0) vec4f {
	return color;
}
`

// TestRenderQuad clears a texture to red and draws a green quad over all of
// it, directly and through a render bundle. The quad vertices start at index
// 2 and are reached through baseVertex, so a wrong baseVertex leaves red pixels.
func TestRenderQuad(t *testing.T) {
	for _, useBundle := range []bool{false, true} {
		name := map[bool]string{false: "pass", true: "bundle"}[useBundle]
		t.Run(name, func(t *testing.T) { testRenderQuad(t, useBundle) })
	}
}

func testRenderQuad(t *testing.T, useBundle bool) {
	const size = 4
	const format = TextureFormatRGBA8Unorm

	device, queue := newTestDevice(t)

	shader := device.CreateShaderModule(&ShaderModuleDescriptor{
		WGSLSource: &ShaderSourceWGSL{Code: quadShader},
	})
	defer shader.Release()

	pipeline := device.CreateRenderPipeline(&RenderPipelineDescriptor{
		Vertex: VertexState{
			Module: shader,
			Buffers: []VertexBufferLayout{{
				ArrayStride: 8,
				StepMode:    VertexStepModeVertex,
				Attributes:  []VertexAttribute{{Format: VertexFormatFloat32x2, ShaderLocation: 0}},
			}},
		},
		Primitive:   PrimitiveState{Topology: PrimitiveTopologyTriangleList},
		Multisample: MultisampleState{Mask: 0xffffffff},
		Fragment: &FragmentState{
			Module:  shader,
			Targets: []ColorTargetState{{Format: format, WriteMask: ColorWriteMaskAll}},
		},
	})
	defer pipeline.Release()

	vertices := device.CreateBufferInit(&BufferInitDescriptor{
		// two unused vertices, then the quad
		Contents: ToBytes([]float32{0, 0, 0, 0, -1, -1, 1, -1, 1, 1, -1, 1}),
		Usage:    BufferUsageVertex,
	})
	defer vertices.Release()

	indices := device.CreateBufferInit(&BufferInitDescriptor{
		Contents: ToBytes([]uint16{0, 1, 2, 0, 2, 3}),
		Usage:    BufferUsageIndex,
	})
	defer indices.Release()

	uniform := device.CreateBufferInit(&BufferInitDescriptor{
		Contents: ToBytes([]float32{0, 1, 0, 1}),
		Usage:    BufferUsageUniform,
	})
	defer uniform.Release()

	bindGroupLayout := pipeline.GetBindGroupLayout(0)
	defer bindGroupLayout.Release()

	bindGroup := device.CreateBindGroup(&BindGroupDescriptor{
		Layout:  bindGroupLayout,
		Entries: []BindGroupEntry{{Binding: 0, Buffer: uniform, Size: WholeSize}},
	})
	defer bindGroup.Release()

	texture := device.CreateTexture(&TextureDescriptor{
		Usage:  TextureUsageRenderAttachment | TextureUsageCopySrc,
		Size:   Extent3D{Width: size, Height: size},
		Format: format,
	})
	defer texture.Release()

	view := texture.CreateView(nil)
	defer view.Release()

	encoder := device.CreateCommandEncoder(nil)
	defer encoder.Release()

	pass := encoder.BeginRenderPass(&RenderPassDescriptor{
		ColorAttachments: []RenderPassColorAttachment{{
			View:       view,
			LoadOp:     LoadOpClear,
			StoreOp:    StoreOpStore,
			ClearValue: ColorRed,
		}},
	})

	if useBundle {
		bundleEncoder := device.CreateRenderBundleEncoder(&RenderBundleEncoderDescriptor{
			ColorFormats: []TextureFormat{format},
		})
		bundleEncoder.SetPipeline(pipeline)
		bundleEncoder.SetBindGroup(0, bindGroup, nil)
		bundleEncoder.SetVertexBuffer(0, vertices, 0, 0)
		bundleEncoder.SetIndexBuffer(indices, IndexFormatUint16, 0, 0)
		bundleEncoder.DrawIndexed(6, 1, 0, 2, 0)
		bundle := bundleEncoder.Finish(nil)
		bundleEncoder.Release()
		defer bundle.Release()

		pass.ExecuteBundles(bundle)
	} else {
		pass.SetPipeline(pipeline)
		pass.SetBindGroup(0, bindGroup, nil)
		pass.SetVertexBuffer(0, vertices, 0, 0)
		pass.SetIndexBuffer(indices, IndexFormatUint16, 0, 0)
		pass.DrawIndexed(6, 1, 0, 2, 0)
	}

	pass.End()
	pass.Release()

	const bytesPerRow = CopyBytesPerRowAlignment
	output := device.CreateBuffer(&BufferDescriptor{
		Size:  bytesPerRow * size,
		Usage: BufferUsageMapRead | BufferUsageCopyDst,
	})
	defer output.Release()

	encoder.CopyTextureToBuffer(
		texture.AsImageCopy(),
		&TexelCopyBufferInfo{
			Buffer: output,
			Layout: TexelCopyBufferLayout{BytesPerRow: bytesPerRow, RowsPerImage: size},
		},
		&Extent3D{Width: size, Height: size, DepthOrArrayLayers: 1},
	)

	commands := encoder.Finish(nil)
	defer commands.Release()
	queue.Submit(commands)

	data := mapRead(t, device, output)
	for y := range size {
		for x := range size {
			offset := y*bytesPerRow + x*4
			require.Equal(t, []byte{0, 255, 0, 255}, data[offset:offset+4], "pixel %d,%d", x, y)
		}
	}
}

func TestInvalidDescriptorReturnsError(t *testing.T) {
	device, _ := newTestDevice(t)

	// MapRead may only be combined with CopyDst
	invalid := &BufferDescriptor{Size: 16, Usage: BufferUsageMapRead | BufferUsageStorage}

	_, err := device.TryCreateBuffer(invalid)
	var wgpuErr Error
	require.ErrorAs(t, err, &wgpuErr)
	require.Contains(t, wgpuErr.Context, "TryCreateBuffer")
	require.NotEmpty(t, wgpuErr.Wrapped.Error())

	_, err = device.TryCreateShaderModule(&ShaderModuleDescriptor{
		WGSLSource: &ShaderSourceWGSL{Code: "this is not wgsl"},
	})
	require.Error(t, err)

	// the error must not leak into the next call
	buffer, err := device.TryCreateBuffer(&BufferDescriptor{Size: 16, Usage: BufferUsageCopyDst})
	require.NoError(t, err)
	buffer.Release()
}

// The constructors for short-lived objects do their work in an init method. Errors must
// still name the method that the user called.
func TestErrorNamesExportedMethod(t *testing.T) {
	device, _ := newTestDevice(t)

	// a pass that is still open makes the encoder invalid
	encoderWithOpenPass := func() *CommandEncoder {
		encoder := device.CreateCommandEncoder(nil)
		t.Cleanup(encoder.BeginComputePass(nil).Release)
		return encoder
	}

	_, err := encoderWithOpenPass().TryFinish(nil)
	require.ErrorContains(t, err, "wgpu.(*CommandEncoder).TryFinish: ")

	texture, _ := newTestTarget(t, device)
	_, err = texture.TryCreateView(&TextureViewDescriptor{Format: TextureFormatRGBA8Unorm, BaseMipLevel: 5, MipLevelCount: 1, ArrayLayerCount: 1})
	require.ErrorContains(t, err, "wgpu.(*Texture).TryCreateView: ")

	defer func() {
		err, _ := recover().(error)
		require.ErrorContains(t, err, "wgpu.(*CommandEncoder).Finish: ")
	}()
	encoderWithOpenPass().Finish(nil)
}

// wgpu-native aborts the process if it gets a count of 0.
func TestCreateViewDefaultCounts(t *testing.T) {
	device, _ := newTestDevice(t)

	texture := device.CreateTexture(&TextureDescriptor{
		Usage:         TextureUsageTextureBinding,
		Dimension:     TextureDimension2D,
		Size:          Extent3D{Width: 16, Height: 16, DepthOrArrayLayers: 6},
		Format:        TextureFormatRGBA8Unorm,
		MipLevelCount: 3,
		SampleCount:   1,
	})
	defer texture.Release()

	for _, descriptor := range []*TextureViewDescriptor{
		{Label: "only a label"},
		{MipLevelCount: MipLevelCountUndefined, ArrayLayerCount: ArrayLayerCountUndefined},
		{Dimension: TextureViewDimension2D, BaseMipLevel: 1, BaseArrayLayer: 2},
		{Dimension: TextureViewDimensionCube},
	} {
		view, err := texture.TryCreateView(descriptor)
		require.NoError(t, err, "%+v", descriptor)
		view.Release()
	}
}

func TestCreateWithoutTryPanicsWithContext(t *testing.T) {
	device, _ := newTestDevice(t)

	defer func() {
		err, ok := recover().(error)
		require.True(t, ok, "expected a panic with an error")
		require.Contains(t, err.Error(), "CreateBuffer")

		var wgpuErr Error
		require.True(t, errors.As(err, &wgpuErr))
	}()

	device.CreateBuffer(&BufferDescriptor{Size: 16, Usage: BufferUsageMapRead | BufferUsageStorage})
}

func TestTextureCopyDefaultStrides(t *testing.T) {
	device, queue := newTestDevice(t)

	texture := device.CreateTexture(&TextureDescriptor{
		Usage:         TextureUsageCopySrc | TextureUsageCopyDst,
		Dimension:     TextureDimension2D,
		Size:          Extent3D{Width: 4, Height: 1, DepthOrArrayLayers: 1},
		Format:        TextureFormatRGBA8Unorm,
		MipLevelCount: 1,
		SampleCount:   1,
	})
	defer texture.Release()

	buffer := device.CreateBuffer(&BufferDescriptor{
		Size:  16,
		Usage: BufferUsageCopySrc | BufferUsageCopyDst,
	})
	defer buffer.Release()

	copyInfo := &TexelCopyTextureInfo{Texture: texture}
	size := &Extent3D{Width: 4, Height: 1, DepthOrArrayLayers: 1}
	pixels := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

	require.NoError(t, queue.TryWriteTexture(copyInfo, pixels, nil, size))
	require.NoError(t, queue.TryWriteTexture(copyInfo, pixels, &TexelCopyBufferLayout{}, size))

	encoder := device.CreateCommandEncoder(nil)
	defer encoder.Release()
	require.NoError(t, encoder.TryCopyTextureToBuffer(copyInfo, &TexelCopyBufferInfo{Buffer: buffer}, size))
	require.NoError(t, encoder.TryCopyBufferToTexture(&TexelCopyBufferInfo{Buffer: buffer}, copyInfo, size))
	commands := encoder.Finish(nil)
	defer commands.Release()
	queue.Submit(commands)

	require.Equal(t, pixels, readBuffer(t, device, queue, buffer))
}

func TestClearBuffer(t *testing.T) {
	device, queue := newTestDevice(t)

	buffer := device.CreateBufferInit(&BufferInitDescriptor{
		Contents: ToBytes([]uint32{1, 2, 3, 4}),
		Usage:    BufferUsageCopySrc | BufferUsageCopyDst,
	})
	defer buffer.Release()

	clearBuffer := func(offset, size uint64) []uint32 {
		encoder := device.CreateCommandEncoder(nil)
		defer encoder.Release()
		require.NoError(t, encoder.TryClearBuffer(buffer, offset, size))
		commands := encoder.Finish(nil)
		defer commands.Release()
		queue.Submit(commands)

		return FromBytes[uint32](readBuffer(t, device, queue, buffer))
	}

	require.Equal(t, []uint32{1, 2, 3, 4}, clearBuffer(0, 0))
	require.Equal(t, []uint32{0, 2, 3, 4}, clearBuffer(0, 4))
	require.Equal(t, []uint32{0, 2, 0, 0}, clearBuffer(8, WholeSize))
}

func TestBindGroupLayoutEntryDefaults(t *testing.T) {
	device, _ := newTestDevice(t)

	for _, entry := range []BindGroupLayoutEntry{
		{Buffer: BufferBindingLayout{MinBindingSize: 16}},
		{Texture: TextureBindingLayout{SampleType: TextureSampleTypeFloat}},
		{Texture: TextureBindingLayout{ViewDimension: TextureViewDimensionCube}},
		{StorageTexture: StorageTextureBindingLayout{Format: TextureFormatRGBA8Unorm}},
	} {
		entry.Visibility = ShaderStageFragment

		layout, err := device.TryCreateBindGroupLayout(&BindGroupLayoutDescriptor{
			Entries: []BindGroupLayoutEntry{entry},
		})
		require.NoError(t, err, "%+v", entry)
		layout.Release()
	}
}

func TestDepthWriteEnabledUndefined(t *testing.T) {
	device, _ := newTestDevice(t)

	shader := device.CreateShaderModule(&ShaderModuleDescriptor{
		WGSLSource: &ShaderSourceWGSL{Code: `@vertex fn vs() -> @builtin(position) vec4f { return vec4f(); }`},
	})
	defer shader.Release()

	for _, format := range []TextureFormat{TextureFormatDepth32Float, TextureFormatStencil8} {
		pipeline, err := device.TryCreateRenderPipeline(&RenderPipelineDescriptor{
			Vertex:       VertexState{Module: shader, EntryPoint: "vs"},
			DepthStencil: &DepthStencilState{Format: format, DepthWriteEnabled: OptionalBoolUndefined},
			Multisample:  MultisampleState{Count: 1, Mask: 0xffffffff},
		})
		require.NoError(t, err)
		pipeline.Release()
	}
}

func TestCreateSamplerDefaults(t *testing.T) {
	device, _ := newTestDevice(t)

	sampler, err := device.TryCreateSampler(&SamplerDescriptor{Label: "only a label"})
	require.NoError(t, err)
	sampler.Release()
}

func TestRequestDeviceWithSomeLimits(t *testing.T) {
	instance := CreateInstance(nil)
	defer instance.Release()

	adapter, err := instance.RequestAdapter(&RequestAdapterOptions{ForceFallbackAdapter: forceFallbackAdapter})
	require.NoError(t, err)
	defer adapter.Release()

	defaults, err := adapter.RequestDevice(nil)
	require.NoError(t, err)
	defer defaults.Release()

	want := defaults.GetLimits()
	want.MaxBindGroups++

	device, err := adapter.RequestDevice(&DeviceDescriptor{
		RequiredLimits: &Limits{MaxBindGroups: want.MaxBindGroups},
	})
	require.NoError(t, err)
	defer device.Release()

	require.Equal(t, want, device.GetLimits())
}

func TestCreateShaderModuleSPIRV(t *testing.T) {
	device, _ := newTestDevice(t)

	// an empty compute shader with the entry point "main"
	shader, err := device.TryCreateShaderModule(&ShaderModuleDescriptor{
		SPIRVSource: &ShaderSourceSPIRV{Code: ToBytes([]uint32{
			0x07230203, 0x00010000, 0, 5, 0, // header, ids are below 5
			0x00020011, 1, // OpCapability Shader
			0x0003000e, 0, 1, // OpMemoryModel Logical GLSL450
			0x0005000f, 5, 3, 0x6e69616d, 0, // OpEntryPoint GLCompute %3 "main"
			0x00060010, 3, 17, 1, 1, 1, // OpExecutionMode %3 LocalSize 1 1 1
			0x00020013, 1, // %1 = OpTypeVoid
			0x00030021, 2, 1, // %2 = OpTypeFunction %1
			0x00050036, 1, 3, 0, 2, // %3 = OpFunction %1 None %2
			0x000200f8, 4, // %4 = OpLabel
			0x000100fd, // OpReturn
			0x00010038, // OpFunctionEnd
		})},
	})
	require.NoError(t, err)
	defer shader.Release()

	pipeline, err := device.TryCreateComputePipeline(&ComputePipelineDescriptor{
		Compute: ProgrammableStageDescriptor{Module: shader, EntryPoint: "main"},
	})
	require.NoError(t, err)
	pipeline.Release()
}

func TestPipelineStatisticsQuery(t *testing.T) {
	instance := CreateInstance(nil)
	t.Cleanup(instance.Release)

	device, queue := newTestDeviceWith(t, instance, &DeviceDescriptor{
		RequiredFeatures: []FeatureName{NativeFeaturePipelineStatisticsQuery},
	})

	querySet, err := device.TryCreateQuerySet(&QuerySetDescriptor{
		Type:               QueryType(NativeQueryTypePipelineStatistics),
		Count:              1,
		PipelineStatistics: []PipelineStatisticName{PipelineStatisticNameComputeShaderInvocations},
	})
	require.NoError(t, err)
	defer querySet.Release()

	shader := device.CreateShaderModule(&ShaderModuleDescriptor{
		WGSLSource: &ShaderSourceWGSL{Code: `@compute @workgroup_size(4) fn main() {}`},
	})
	defer shader.Release()

	pipeline := device.CreateComputePipeline(&ComputePipelineDescriptor{
		Compute: ProgrammableStageDescriptor{Module: shader},
	})
	defer pipeline.Release()

	result := device.CreateBuffer(&BufferDescriptor{
		Size:  8,
		Usage: BufferUsageQueryResolve | BufferUsageCopySrc,
	})
	defer result.Release()

	encoder := device.CreateCommandEncoder(nil)
	defer encoder.Release()

	pass := encoder.BeginComputePass(nil)
	pass.SetPipeline(pipeline)
	pass.BeginPipelineStatisticsQuery(querySet, 0)
	pass.DispatchWorkgroups(3, 1, 1)
	pass.EndPipelineStatisticsQuery()
	pass.End()
	pass.Release()

	encoder.ResolveQuerySet(querySet, 0, 1, result, 0)
	commands := encoder.Finish(nil)
	defer commands.Release()
	queue.Submit(commands)

	require.Equal(t, []uint64{12}, FromBytes[uint64](readBuffer(t, device, queue, result)))
}

func TestImmediatesUpToLimit(t *testing.T) {
	instance := CreateInstance(nil)
	t.Cleanup(instance.Release)

	device, _ := newTestDeviceWith(t, instance, &DeviceDescriptor{
		RequiredFeatures: []FeatureName{NativeFeatureImmediates},
		RequiredLimits:   &Limits{MaxImmediateSize: 64},
	})

	layout, err := device.TryCreatePipelineLayout(&PipelineLayoutDescriptor{EnableImmediates: true})
	require.NoError(t, err)
	defer layout.Release()

	shader := device.CreateShaderModule(&ShaderModuleDescriptor{
		WGSLSource: &ShaderSourceWGSL{Code: `
// DX12 only supports structs here, https://github.com/gfx-rs/wgpu/issues/5683
struct Immediates { color: vec4f }
var<immediate> immediates: Immediates;
@vertex fn vs() -> @builtin(position) vec4f { return vec4f(); }
@fragment fn fs() -> @location(0) vec4f { return immediates.color; }`},
	})
	defer shader.Release()

	pipeline, err := device.TryCreateRenderPipeline(&RenderPipelineDescriptor{
		Layout:      layout,
		Vertex:      VertexState{Module: shader},
		Multisample: MultisampleState{Mask: 0xffffffff},
		Fragment: &FragmentState{
			Module:  shader,
			Targets: []ColorTargetState{{Format: TextureFormatRGBA8Unorm, WriteMask: ColorWriteMaskAll}},
		},
	})
	require.NoError(t, err)
	defer pipeline.Release()

	texture := device.CreateTexture(&TextureDescriptor{
		Usage:  TextureUsageRenderAttachment,
		Size:   Extent3D{Width: 1},
		Format: TextureFormatRGBA8Unorm,
	})
	defer texture.Release()
	view := texture.CreateView(nil)
	defer view.Release()

	encoder := device.CreateCommandEncoder(nil)
	defer encoder.Release()

	pass := encoder.BeginRenderPass(&RenderPassDescriptor{
		ColorAttachments: []RenderPassColorAttachment{{View: view, LoadOp: LoadOpClear, StoreOp: StoreOpStore}},
	})
	pass.SetPipeline(pipeline)
	pass.SetImmediates(0, make([]byte, 64))
	pass.Draw(3, 1, 0, 0)
	pass.End()
	pass.Release()

	commands, err := encoder.TryFinish(nil)
	require.NoError(t, err)
	commands.Release()
}
