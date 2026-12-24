//go:build js

package wgpu

import (
	"cmp"
	"fmt"
	"syscall/js"
)

var (
	jsObject = js.Global().Get("Object")
	jsArray  = js.Global().Get("Array")
)

// reusedObjects hands out JS objects that are filled again on every call instead of
// creating new ones, which avoids the object creation and the finalizer syscall/js
// registers for each new object. This is safe because WebGPU copies a descriptor when
// the method is called, and Go on wasm runs on a single thread.
// Every fill must set all fields, using undefined for absent ones.
type reusedObjects struct {
	ctor    js.Value
	objects []js.Value
}

func (c *reusedObjects) get(idx int) js.Value {
	for len(c.objects) <= idx {
		c.objects = append(c.objects, c.ctor.New())
	}
	return c.objects[idx]
}

// enumToJS converts the given non-bit-flag enum value to a type that
// can be passed as an argument to JavaScript. Bit flag enums should be
// passed as a uint.
//
// The JS strings are cached: passing a Go string to JS creates a new JS string,
// a heap allocation and a finalizer every time.
func enumToJS[E fmt.Stringer](s E) js.Value {
	ss := s.String()
	if ss == "undefined" {
		return js.Undefined()
	}

	value, ok := enumStrings[ss]
	if !ok {
		value = js.ValueOf(ss)
		enumStrings[ss] = value
	}

	return value
}

// enumStrings needs no lock, Go on wasm runs on a single thread.
var enumStrings = map[string]js.Value{}

// labelStrings caches labels like enumStrings, but labels can be built dynamically,
// so the cache is limited to maxLabelStrings entries.
var labelStrings = map[string]js.Value{}

const maxLabelStrings = 1024

// labelToJS converts the label to a JS string, reusing the JS string for repeated labels.
func labelToJS(label string) js.Value {
	if value, ok := labelStrings[label]; ok {
		return value
	}

	if len(labelStrings) >= maxLabelStrings {
		// map iteration order is random, so this drops a random entry
		for key := range labelStrings {
			delete(labelStrings, key)
			break
		}
	}

	value := js.ValueOf(label)
	labelStrings[label] = value
	return value
}

// pointerToJS converts the given pointer value to a type that can be
// passed as an argument to JavaScript. It must implement a toJS method.
// Returning js.Value instead of any avoids a heap allocation per call for handles.
func pointerToJS[T any, P interface {
	*T
	toJS() js.Value
}](v P) js.Value {
	if v == nil {
		return js.Undefined()
	}
	return v.toJS()
}

// uint32ToJS converts the given uint32 value to a type that can be
// passed as an argument to JavaScript.
func uint32ToJS(v uint32) any {
	if v == LimitU32Undefined {
		return js.Undefined()
	}
	return v
}

// uint64ToJS converts the given uint64 value to a type that can be
// passed as an argument to JavaScript.
func uint64ToJS(v uint64) any {
	if v == LimitU64Undefined {
		return js.Undefined()
	}
	return v
}

func (g Color) toJS() js.Value {
	return js.ValueOf([]any{g.R, g.G, g.B, g.A})
}

func (g Extent3D) toJS() js.Value {
	return js.ValueOf([]any{g.Width, g.Height, g.DepthOrArrayLayers})
}

func (g Origin3D) toJS() js.Value {
	return js.ValueOf([]any{g.X, g.Y, g.Z})
}

func (g *RequestAdapterOptions) toJS() js.Value {
	result := make(map[string]any)
	result["powerPreference"] = enumToJS(g.PowerPreference)
	result["forceFallbackAdapter"] = g.ForceFallbackAdapter
	return js.ValueOf(result)
}

func (g *DeviceDescriptor) toJS() js.Value {
	result := make(map[string]any)
	result["label"] = labelToJS(g.Label)
	result["requiredFeatures"] = sliceToJS(g.RequiredFeatures, enumToJS[FeatureName])
	if g.RequiredLimits != nil {
		result["requiredLimits"] = g.RequiredLimits.toJS()
	}
	return js.ValueOf(result)
}

func (g *SurfaceConfiguration) toJS() js.Value {
	result := make(map[string]any)
	result["usage"] = uint32(cmp.Or(g.Usage, TextureUsageRenderAttachment))
	result["format"] = enumToJS(g.Format)
	result["alphaMode"] = enumToJS(g.AlphaMode)
	result["viewFormats"] = sliceToJS(g.ViewFormats, enumToJS[TextureFormat])
	return js.ValueOf(result)
}

func (g *TextureDescriptor) toJS() js.Value {
	size := g.Size
	size.Height = cmp.Or(size.Height, 1)
	size.DepthOrArrayLayers = cmp.Or(size.DepthOrArrayLayers, 1)

	return js.ValueOf(map[string]any{
		"label":         labelToJS(g.Label),
		"usage":         uint32(g.Usage),
		"dimension":     enumToJS(g.Dimension),
		"size":          size.toJS(),
		"format":        enumToJS(g.Format),
		"mipLevelCount": cmp.Or(g.MipLevelCount, 1),
		"sampleCount":   cmp.Or(g.SampleCount, 1),
		"viewFormats":   sliceToJS(g.ViewFormats, enumToJS[TextureFormat]),
	})
}

var textureViewDescriptor = jsObject.New()

func (g *TextureViewDescriptor) toJS() js.Value {
	result := textureViewDescriptor
	result.Set("label", labelToJS(g.Label))
	result.Set("format", enumToJS(g.Format))
	result.Set("dimension", enumToJS(g.Dimension))
	result.Set("baseMipLevel", g.BaseMipLevel)
	result.Set("mipLevelCount", uint32ToJS(cmp.Or(g.MipLevelCount, MipLevelCountUndefined)))
	result.Set("baseArrayLayer", g.BaseArrayLayer)
	result.Set("arrayLayerCount", uint32ToJS(cmp.Or(g.ArrayLayerCount, ArrayLayerCountUndefined)))
	result.Set("aspect", enumToJS(g.Aspect))
	return result
}

var commandEncoderDescriptor = jsObject.New()

func (g *CommandEncoderDescriptor) toJS() js.Value {
	commandEncoderDescriptor.Set("label", labelToJS(g.Label))
	return commandEncoderDescriptor
}

func (g *RenderBundleEncoderDescriptor) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"label":              labelToJS(g.Label),
		"colorFormats":       sliceToJS(g.ColorFormats, enumToJS[TextureFormat]),
		"depthStencilFormat": enumToJS(g.DepthStencilFormat),
		"sampleCount":        cmp.Or(g.SampleCount, 1),
		"depthReadOnly":      g.DepthReadOnly,
		"stencilReadOnly":    g.StencilReadOnly,
	})
}

var commandBufferDescriptor = jsObject.New()

func (g *CommandBufferDescriptor) toJS() js.Value {
	commandBufferDescriptor.Set("label", labelToJS(g.Label))
	return commandBufferDescriptor
}

func (g *BufferDescriptor) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"label":            labelToJS(g.Label),
		"size":             g.Size,
		"usage":            uint32(g.Usage),
		"mappedAtCreation": g.MappedAtCreation,
	})
}

func (g *TexelCopyBufferInfo) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"buffer":       pointerToJS(g.Buffer),
		"offset":       g.Layout.Offset,
		"bytesPerRow":  uint32ToJS(cmp.Or(g.Layout.BytesPerRow, CopyStrideUndefined)),
		"rowsPerImage": uint32ToJS(cmp.Or(g.Layout.RowsPerImage, CopyStrideUndefined)),
	})
}

func (g *TexelCopyTextureInfo) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"texture":  pointerToJS(g.Texture),
		"mipLevel": g.MipLevel,
		"origin":   g.Origin.toJS(),
		"aspect":   enumToJS(g.Aspect),
	})
}

func (g *TexelCopyBufferLayout) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"offset":       g.Offset,
		"bytesPerRow":  uint32ToJS(cmp.Or(g.BytesPerRow, CopyStrideUndefined)),
		"rowsPerImage": uint32ToJS(cmp.Or(g.RowsPerImage, CopyStrideUndefined)),
	})
}

func (g *QuerySetDescriptor) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"label": labelToJS(g.Label),
		"type":  enumToJS(g.Type),
		"count": g.Count,
	})
}

// toJS returns undefined if no timestamps should be written.
func (g *PassTimestampWrites) toJS() js.Value {
	if g == nil || g.QuerySet == nil {
		return js.Undefined()
	}
	result := map[string]any{"querySet": g.QuerySet.toJS()}
	if g.BeginningOfPassWriteIndex != QuerySetIndexUndefined {
		result["beginningOfPassWriteIndex"] = g.BeginningOfPassWriteIndex
	}
	if g.EndOfPassWriteIndex != QuerySetIndexUndefined {
		result["endOfPassWriteIndex"] = g.EndOfPassWriteIndex
	}
	return js.ValueOf(result)
}

var (
	renderPassDescriptor       = jsObject.New()
	renderPassColorArray       = jsArray.New()
	renderPassColorAttachments = reusedObjects{ctor: jsObject}
	renderPassClearValues      = reusedObjects{ctor: jsArray}
	renderPassDepthStencil     = jsObject.New()
)

func (g *RenderPassDescriptor) toJS() js.Value {
	renderPassColorArray.Set("length", len(g.ColorAttachments))
	for idx := range g.ColorAttachments {
		renderPassColorArray.SetIndex(idx, g.ColorAttachments[idx].toJS(idx))
	}

	result := renderPassDescriptor
	result.Set("colorAttachments", renderPassColorArray)
	result.Set("depthStencilAttachment", pointerToJS(g.DepthStencilAttachment))
	result.Set("timestampWrites", g.TimestampWrites.toJS())
	return result
}

// toJS fills the reused attachment object at idx.
// It returns null for an unused slot, which has no view.
func (g *RenderPassColorAttachment) toJS(idx int) js.Value {
	if g.View == nil {
		return js.Null()
	}

	clearValue := renderPassClearValues.get(idx)
	clearValue.SetIndex(0, g.ClearValue.R)
	clearValue.SetIndex(1, g.ClearValue.G)
	clearValue.SetIndex(2, g.ClearValue.B)
	clearValue.SetIndex(3, g.ClearValue.A)

	result := renderPassColorAttachments.get(idx)
	result.Set("view", g.View.jsValue)
	result.Set("loadOp", enumToJS(g.LoadOp))
	result.Set("storeOp", enumToJS(g.StoreOp))
	result.Set("clearValue", clearValue)
	result.Set("resolveTarget", pointerToJS(g.ResolveTarget))
	return result
}

func (g *RenderPassDepthStencilAttachment) toJS() js.Value {
	result := renderPassDepthStencil
	result.Set("view", pointerToJS(g.View))
	result.Set("depthClearValue", g.DepthClearValue)
	result.Set("stencilClearValue", g.StencilClearValue)
	result.Set("depthReadOnly", g.DepthReadOnly)
	result.Set("stencilReadOnly", g.StencilReadOnly)

	// https://www.w3.org/TR/webgpu/#abstract-opdef-gpurenderpassdepthstencilattachment-gpurenderpassdepthstencilattachment-valid-usage
	var depthLoadOp, depthStoreOp, stencilLoadOp, stencilStoreOp any = js.Undefined(), js.Undefined(), js.Undefined(), js.Undefined()
	if !g.DepthReadOnly {
		depthLoadOp, depthStoreOp = enumToJS(g.DepthLoadOp), enumToJS(g.DepthStoreOp)
	}
	if !g.StencilReadOnly {
		stencilLoadOp, stencilStoreOp = enumToJS(g.StencilLoadOp), enumToJS(g.StencilStoreOp)
	}

	result.Set("depthLoadOp", depthLoadOp)
	result.Set("depthStoreOp", depthStoreOp)
	result.Set("stencilLoadOp", stencilLoadOp)
	result.Set("stencilStoreOp", stencilStoreOp)
	return result
}

func (g *RenderPipelineDescriptor) toJS() js.Value {
	result := make(map[string]any)
	if g.Layout != nil {
		result["layout"] = pointerToJS(g.Layout)
	} else {
		result["layout"] = "auto"
	}
	result["vertex"] = g.Vertex.toJS()
	result["primitive"] = g.Primitive.toJS()
	result["depthStencil"] = pointerToJS(g.DepthStencil)
	result["multisample"] = g.Multisample.toJS()
	result["fragment"] = pointerToJS(g.Fragment)
	return js.ValueOf(result)
}

func (g *SamplerDescriptor) toJS() js.Value {
	result := make(map[string]any)
	result["addressModeU"] = enumToJS(g.AddressModeU)
	result["addressModeV"] = enumToJS(g.AddressModeV)
	result["addressModeW"] = enumToJS(g.AddressModeW)
	result["magFilter"] = enumToJS(g.MagFilter)
	result["minFilter"] = enumToJS(g.MinFilter)
	result["mipmapFilter"] = enumToJS(g.MipmapFilter)
	result["lodMinClamp"] = g.LodMinClamp
	result["lodMaxClamp"] = g.LodMaxClamp
	result["compare"] = enumToJS(g.Compare)
	result["maxAnisotropy"] = cmp.Or(g.MaxAnisotropy, 1)
	return js.ValueOf(result)
}

// entryPointToJS returns undefined for an empty name, so that the browser
// uses the only entry point of the stage.
func entryPointToJS(name string) any {
	if name == "" {
		return js.Undefined()
	}
	return name
}

func (g *ProgrammableStageDescriptor) toJS() js.Value {
	return js.ValueOf(map[string]any{
		"module":     pointerToJS(g.Module),
		"entryPoint": entryPointToJS(g.EntryPoint),
	})
}

// toJS converts the limits to a JS GPUSupportedLimits-style object,
// only including the limits that are set.
func (g *Limits) toJS() map[string]any {
	result := make(map[string]any)
	u32 := func(name string, v uint32) {
		if v != 0 && v != LimitU32Undefined {
			result[name] = v
		}
	}
	u64 := func(name string, v uint64) {
		if v != 0 && v != LimitU64Undefined {
			result[name] = v
		}
	}
	u32("maxTextureDimension1D", g.MaxTextureDimension1D)
	u32("maxTextureDimension2D", g.MaxTextureDimension2D)
	u32("maxTextureDimension3D", g.MaxTextureDimension3D)
	u32("maxTextureArrayLayers", g.MaxTextureArrayLayers)
	u32("maxBindGroups", g.MaxBindGroups)
	u32("maxBindingsPerBindGroup", g.MaxBindingsPerBindGroup)
	u32("maxDynamicUniformBuffersPerPipelineLayout", g.MaxDynamicUniformBuffersPerPipelineLayout)
	u32("maxDynamicStorageBuffersPerPipelineLayout", g.MaxDynamicStorageBuffersPerPipelineLayout)
	u32("maxSampledTexturesPerShaderStage", g.MaxSampledTexturesPerShaderStage)
	u32("maxSamplersPerShaderStage", g.MaxSamplersPerShaderStage)
	u32("maxStorageBuffersPerShaderStage", g.MaxStorageBuffersPerShaderStage)
	u32("maxStorageTexturesPerShaderStage", g.MaxStorageTexturesPerShaderStage)
	u32("maxUniformBuffersPerShaderStage", g.MaxUniformBuffersPerShaderStage)
	u64("maxUniformBufferBindingSize", g.MaxUniformBufferBindingSize)
	u64("maxStorageBufferBindingSize", g.MaxStorageBufferBindingSize)
	u32("minUniformBufferOffsetAlignment", g.MinUniformBufferOffsetAlignment)
	u32("minStorageBufferOffsetAlignment", g.MinStorageBufferOffsetAlignment)
	u32("maxVertexBuffers", g.MaxVertexBuffers)
	u64("maxBufferSize", g.MaxBufferSize)
	u32("maxVertexAttributes", g.MaxVertexAttributes)
	u32("maxVertexBufferArrayStride", g.MaxVertexBufferArrayStride)
	u32("maxInterStageShaderVariables", g.MaxInterStageShaderVariables)
	u32("maxColorAttachments", g.MaxColorAttachments)
	u32("maxColorAttachmentBytesPerSample", g.MaxColorAttachmentBytesPerSample)
	u32("maxComputeWorkgroupStorageSize", g.MaxComputeWorkgroupStorageSize)
	u32("maxComputeInvocationsPerWorkgroup", g.MaxComputeInvocationsPerWorkgroup)
	u32("maxComputeWorkgroupSizeX", g.MaxComputeWorkgroupSizeX)
	u32("maxComputeWorkgroupSizeY", g.MaxComputeWorkgroupSizeY)
	u32("maxComputeWorkgroupSizeZ", g.MaxComputeWorkgroupSizeZ)
	u32("maxComputeWorkgroupsPerDimension", g.MaxComputeWorkgroupsPerDimension)
	u32("maxImmediateSize", g.MaxImmediateSize)
	return result
}

// limitsFromJS reads the GPUSupportedLimits object. Limits the browser does not
// report are returned as undefined, so that toJS does not request them.
func limitsFromJS(j js.Value) Limits {
	u32 := func(name string) uint32 {
		v := j.Get(name)
		if v.Type() != js.TypeNumber {
			return LimitU32Undefined
		}
		return uint32(v.Int())
	}
	u64 := func(name string) uint64 {
		v := j.Get(name)
		if v.Type() != js.TypeNumber {
			return LimitU64Undefined
		}
		return uint64(v.Float())
	}

	return Limits{
		// removed from the WebGPU spec, not reported by all browsers
		MaxInterStageShaderComponents:             LimitU32Undefined,
		MaxTextureDimension1D:                     u32("maxTextureDimension1D"),
		MaxTextureDimension2D:                     u32("maxTextureDimension2D"),
		MaxTextureDimension3D:                     u32("maxTextureDimension3D"),
		MaxTextureArrayLayers:                     u32("maxTextureArrayLayers"),
		MaxBindingsPerBindGroup:                   u32("maxBindingsPerBindGroup"),
		MaxBindGroups:                             u32("maxBindGroups"),
		MaxDynamicUniformBuffersPerPipelineLayout: u32("maxDynamicUniformBuffersPerPipelineLayout"),
		MaxDynamicStorageBuffersPerPipelineLayout: u32("maxDynamicStorageBuffersPerPipelineLayout"),
		MaxSampledTexturesPerShaderStage:          u32("maxSampledTexturesPerShaderStage"),
		MaxSamplersPerShaderStage:                 u32("maxSamplersPerShaderStage"),
		MaxStorageBuffersPerShaderStage:           u32("maxStorageBuffersPerShaderStage"),
		MaxStorageTexturesPerShaderStage:          u32("maxStorageTexturesPerShaderStage"),
		MaxUniformBuffersPerShaderStage:           u32("maxUniformBuffersPerShaderStage"),
		MaxUniformBufferBindingSize:               u64("maxUniformBufferBindingSize"),
		MaxStorageBufferBindingSize:               u64("maxStorageBufferBindingSize"),
		MinUniformBufferOffsetAlignment:           u32("minUniformBufferOffsetAlignment"),
		MinStorageBufferOffsetAlignment:           u32("minStorageBufferOffsetAlignment"),
		MaxVertexBuffers:                          u32("maxVertexBuffers"),
		MaxBufferSize:                             u64("maxBufferSize"),
		MaxVertexAttributes:                       u32("maxVertexAttributes"),
		MaxVertexBufferArrayStride:                u32("maxVertexBufferArrayStride"),
		MaxInterStageShaderVariables:              u32("maxInterStageShaderVariables"),
		MaxColorAttachments:                       u32("maxColorAttachments"),
		MaxColorAttachmentBytesPerSample:          u32("maxColorAttachmentBytesPerSample"),
		MaxComputeWorkgroupStorageSize:            u32("maxComputeWorkgroupStorageSize"),
		MaxComputeInvocationsPerWorkgroup:         u32("maxComputeInvocationsPerWorkgroup"),
		MaxComputeWorkgroupSizeX:                  u32("maxComputeWorkgroupSizeX"),
		MaxComputeWorkgroupSizeY:                  u32("maxComputeWorkgroupSizeY"),
		MaxComputeWorkgroupSizeZ:                  u32("maxComputeWorkgroupSizeZ"),
		MaxComputeWorkgroupsPerDimension:          u32("maxComputeWorkgroupsPerDimension"),
		MaxImmediateSize:                          u32("maxImmediateSize"),
	}
}
