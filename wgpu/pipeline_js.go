//go:build js

package wgpu

import (
	"cmp"
	"syscall/js"
)

// PipelineLayoutDescriptor as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpupipelinelayoutdescriptor
type PipelineLayoutDescriptor struct {
	Label            string
	BindGroupLayouts []*BindGroupLayout
}

func (g *PipelineLayoutDescriptor) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"bindGroupLayouts": sliceToJS(g.BindGroupLayouts, pointerToJS[BindGroupLayout]),
	})
}

// VertexAttribute as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpuvertexattribute
type VertexAttribute struct {
	Format         VertexFormat
	Offset         uint64
	ShaderLocation uint32
}

func (g VertexAttribute) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"format":         enumToJS(g.Format),
		"offset":         g.Offset,
		"shaderLocation": g.ShaderLocation,
	})
}

// VertexBufferLayout as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpuvertexbufferlayout
type VertexBufferLayout struct {
	ArrayStride uint64
	StepMode    VertexStepMode
	Attributes  []VertexAttribute
}

func (g VertexBufferLayout) toJS() js.Value {
	result := make(map[string]any)
	result["arrayStride"] = g.ArrayStride
	result["stepMode"] = enumToJS(g.StepMode)
	result["attributes"] = sliceToJS(g.Attributes, VertexAttribute.toJS)
	return js.ValueOf(result)
}

// VertexState as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpuvertexstate
type VertexState struct {
	Module *ShaderModule
	// EntryPoint can be empty if the module has only one entry point for the stage.
	EntryPoint string
	Buffers    []VertexBufferLayout
}

func (g VertexState) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"module":     pointerToJS(g.Module),
		"entryPoint": entryPointToJS(g.EntryPoint),
		"buffers":    sliceToJS(g.Buffers, VertexBufferLayout.toJS),
	})
}

// PrimitiveState as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpuprimitivestate
type PrimitiveState struct {
	Topology         PrimitiveTopology
	StripIndexFormat IndexFormat
	FrontFace        FrontFace
	CullMode         CullMode
}

func (g PrimitiveState) toJS() js.Value {
	result := make(map[string]any)
	result["topology"] = enumToJS(g.Topology)
	result["stripIndexFormat"] = enumToJS(g.StripIndexFormat)
	result["frontFace"] = enumToJS(g.FrontFace)
	result["cullMode"] = enumToJS(g.CullMode)
	return js.ValueOf(result)
}

// StencilFaceState as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpustencilfacestate
type StencilFaceState struct {
	Compare     CompareFunction
	FailOp      StencilOperation
	DepthFailOp StencilOperation
	PassOp      StencilOperation
}

func (g StencilFaceState) toJS() js.Value {
	result := make(map[string]any)
	result["compare"] = enumToJS(g.Compare)
	result["failOp"] = enumToJS(g.FailOp)
	result["depthFailOp"] = enumToJS(g.DepthFailOp)
	result["passOp"] = enumToJS(g.PassOp)
	return js.ValueOf(result)
}

// DepthStencilState as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpudepthstencilstate
type DepthStencilState struct {
	Format TextureFormat
	// DepthWriteEnabled treats OptionalBoolUndefined as false.
	DepthWriteEnabled OptionalBool
	DepthCompare      CompareFunction
	StencilFront      StencilFaceState
	StencilBack       StencilFaceState
	// StencilReadMask and StencilWriteMask have no default. Use 0xffffffff for all bits.
	StencilReadMask     uint32
	StencilWriteMask    uint32
	DepthBias           int32
	DepthBiasSlopeScale float32
	DepthBiasClamp      float32
}

func (g DepthStencilState) toJS() js.Value {
	result := make(map[string]any)
	result["format"] = enumToJS(g.Format)
	result["depthWriteEnabled"] = g.DepthWriteEnabled == OptionalBoolTrue
	result["depthCompare"] = enumToJS(g.DepthCompare)
	result["stencilFront"] = g.StencilFront.toJS()
	result["stencilBack"] = g.StencilBack.toJS()
	result["stencilReadMask"] = g.StencilReadMask
	result["stencilWriteMask"] = g.StencilWriteMask
	result["depthBias"] = g.DepthBias
	result["depthBiasSlopeScale"] = g.DepthBiasSlopeScale
	result["depthBiasClamp"] = g.DepthBiasClamp
	return js.ValueOf(result)
}

// MultisampleState as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpumultisamplestate
type MultisampleState struct {
	// Count defaults to 1 if it is 0.
	Count uint32
	// Mask has no default: 0 draws nothing. Use 0xffffffff to draw all samples.
	Mask                   uint32
	AlphaToCoverageEnabled bool
}

func (g MultisampleState) toJS() js.Value {
	result := make(map[string]any)
	result["count"] = cmp.Or(g.Count, 1)
	result["mask"] = g.Mask
	result["alphaToCoverageEnabled"] = g.AlphaToCoverageEnabled
	return js.ValueOf(result)
}

// BlendComponent as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpublendcomponent
type BlendComponent struct {
	Operation BlendOperation
	SrcFactor BlendFactor
	DstFactor BlendFactor
}

func (g BlendComponent) toJS() js.Value {
	result := make(map[string]any)
	result["operation"] = enumToJS(g.Operation)
	result["srcFactor"] = enumToJS(g.SrcFactor)
	result["dstFactor"] = enumToJS(g.DstFactor)
	return js.ValueOf(result)
}

// BlendState as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpublendstate
type BlendState struct {
	Color BlendComponent
	Alpha BlendComponent
}

func (g BlendState) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"color": g.Color.toJS(),
		"alpha": g.Alpha.toJS(),
	})
}

// ColorTargetState as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpucolortargetstate
type ColorTargetState struct {
	Format TextureFormat
	Blend  *BlendState
	// WriteMask has no default: 0 writes nothing. Use ColorWriteMaskAll to write all channels.
	WriteMask ColorWriteMask
}

func (g ColorTargetState) toJS() js.Value {
	result := make(map[string]any)
	result["format"] = enumToJS(g.Format)
	result["blend"] = pointerToJS(g.Blend)
	result["writeMask"] = uint32(g.WriteMask)
	return js.ValueOf(result)
}

// FragmentState as described:
// https://gpuweb.github.io/gpuweb/#dictdef-gpufragmentstate
type FragmentState struct {
	Module *ShaderModule
	// EntryPoint can be empty if the module has only one entry point for the stage.
	EntryPoint string
	Targets    []ColorTargetState
}

func (g FragmentState) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"module":     pointerToJS(g.Module),
		"entryPoint": entryPointToJS(g.EntryPoint),
		"targets":    sliceToJS(g.Targets, ColorTargetState.toJS),
	})
}

// RenderPipeline as described:
// https://gpuweb.github.io/gpuweb/#gpurenderpipeline

// GetBindGroupLayout as described:
// https://gpuweb.github.io/gpuweb/#dom-gpupipelinebase-getbindgrouplayout
func (g *RenderPipeline) GetBindGroupLayout(index uint32) *BindGroupLayout {
	jsLayout := g.jsValue.Call("getBindGroupLayout", index)
	return &BindGroupLayout{
		jsValue: jsLayout,
	}
}
