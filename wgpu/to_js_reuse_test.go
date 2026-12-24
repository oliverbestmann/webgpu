//go:build js

package wgpu

import (
	"strconv"
	"syscall/js"
	"testing"

	"github.com/stretchr/testify/require"
)

func jsonOf(v js.Value) string {
	return js.Global().Get("JSON").Call("stringify", v).String()
}

func TestRenderPassDescriptorReuse(t *testing.T) {
	view := &TextureView{jsValue: js.ValueOf("view")}

	full := &RenderPassDescriptor{
		ColorAttachments: []RenderPassColorAttachment{
			{View: view, LoadOp: LoadOpClear, StoreOp: StoreOpStore, ClearValue: Color{R: 1}},
			{View: view, LoadOp: LoadOpLoad, StoreOp: StoreOpStore},
		},
		DepthStencilAttachment: &RenderPassDepthStencilAttachment{
			View: view, DepthLoadOp: LoadOpClear, DepthStoreOp: StoreOpStore, DepthClearValue: 1,
			StencilReadOnly: true,
		},
	}

	got := jsonOf(full.toJS())
	want := `{"colorAttachments":[` +
		`{"view":"view","loadOp":"clear","storeOp":"store","clearValue":[1,0,0,0]},` +
		`{"view":"view","loadOp":"load","storeOp":"store","clearValue":[0,0,0,0]}],` +
		`"depthStencilAttachment":{"view":"view","depthClearValue":1,"stencilClearValue":0,` +
		`"depthReadOnly":false,"stencilReadOnly":true,"depthLoadOp":"clear","depthStoreOp":"store"}}`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}

	// a smaller descriptor must not keep fields or attachments of the previous one
	small := &RenderPassDescriptor{
		ColorAttachments: []RenderPassColorAttachment{{}, {View: view, LoadOp: LoadOpLoad, StoreOp: StoreOpDiscard}},
	}

	got = jsonOf(small.toJS())
	want = `{"colorAttachments":[null,{"view":"view","loadOp":"load","storeOp":"discard","clearValue":[0,0,0,0]}]}`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestBindGroupDescriptorReuse(t *testing.T) {
	layout := &BindGroupLayout{jsValue: js.ValueOf("layout")}
	buffer := &Buffer{jsValue: js.ValueOf("buffer")}
	sampler := &Sampler{jsValue: js.ValueOf("sampler")}

	first := BindGroupDescriptor{
		Layout: layout,
		Entries: []BindGroupEntry{
			{Binding: 0, Buffer: buffer, Offset: 16, Size: LimitU64Undefined},
			{Binding: 1, Sampler: sampler},
			{Binding: 2, Buffer: buffer},
		},
	}

	got := jsonOf(first.toJS())
	want := `{"layout":"layout","entries":[{"binding":0,"resource":{"buffer":"buffer","offset":16}},{"binding":1,"resource":"sampler"},{"binding":2,"resource":{"buffer":"buffer","offset":0}}]}`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}

	// entry 0 switches from a buffer to a sampler, the entry count shrinks
	second := BindGroupDescriptor{
		Layout:  layout,
		Entries: []BindGroupEntry{{Binding: 2, Sampler: sampler}},
	}

	got = jsonOf(second.toJS())
	want = `{"layout":"layout","entries":[{"binding":2,"resource":"sampler"}]}`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestTextureViewDescriptorDefaultCounts(t *testing.T) {
	explicit := &TextureViewDescriptor{MipLevelCount: 2, ArrayLayerCount: 3}
	got := jsonOf(explicit.toJS())
	want := `{"label":"","baseMipLevel":0,"mipLevelCount":2,"baseArrayLayer":0,"arrayLayerCount":3}`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}

	// undefined fields are missing in the JSON
	for _, descriptor := range []*TextureViewDescriptor{
		{},
		{MipLevelCount: MipLevelCountUndefined, ArrayLayerCount: ArrayLayerCountUndefined},
	} {
		got := jsonOf(descriptor.toJS())
		want := `{"label":"","baseMipLevel":0,"baseArrayLayer":0}`
		if got != want {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
	}
}

func TestLabelCacheIsBounded(t *testing.T) {
	for idx := range 2 * maxLabelStrings {
		label := strconv.Itoa(idx)
		if got := labelToJS(label).String(); got != label {
			t.Fatalf("got %q, want %q", got, label)
		}
	}

	if len(labelStrings) != maxLabelStrings {
		t.Fatalf("cache has %d entries, want %d", len(labelStrings), maxLabelStrings)
	}
}

func TestTexelCopyDefaultStrides(t *testing.T) {
	buffer := &Buffer{jsValue: js.ValueOf("buffer")}

	for _, layout := range []TexelCopyBufferLayout{
		{Offset: 4},
		{Offset: 4, BytesPerRow: CopyStrideUndefined, RowsPerImage: CopyStrideUndefined},
	} {
		require.JSONEq(t, `{"offset":4}`, jsonOf(layout.toJS()))

		info := TexelCopyBufferInfo{Buffer: buffer, Layout: layout}
		require.JSONEq(t, `{"buffer":"buffer","offset":4}`, jsonOf(info.toJS()))
	}
}

func TestTextureDescriptorDefaults(t *testing.T) {
	descriptor := &TextureDescriptor{Usage: TextureUsageCopyDst, Size: Extent3D{Width: 4}}
	require.JSONEq(t, `{"label":"","usage":2,"size":[4,1,1],"viewFormats":[]}`, jsonOf(descriptor.toJS()))

	descriptor.MipLevelCount = 2
	descriptor.SampleCount = 4
	require.JSONEq(t, `{"label":"","usage":2,"size":[4,1,1],"mipLevelCount":2,"sampleCount":4,"viewFormats":[]}`, jsonOf(descriptor.toJS()))
}

func TestUnsetFieldsAreUndefined(t *testing.T) {
	require.JSONEq(t, `{"mask":0,"alphaToCoverageEnabled":false}`, jsonOf(MultisampleState{}.toJS()))
	require.True(t, (&RenderBundleEncoderDescriptor{}).toJS().Get("sampleCount").IsUndefined())
	require.True(t, (&SamplerDescriptor{}).toJS().Get("maxAnisotropy").IsUndefined())
	require.True(t, (&SurfaceConfiguration{}).toJS().Get("usage").IsUndefined())

	require.Equal(t, 4, MultisampleState{Count: 4}.toJS().Get("count").Int())
	require.Equal(t, 4, (&RenderBundleEncoderDescriptor{SampleCount: 4}).toJS().Get("sampleCount").Int())
	require.Equal(t, 8, (&SamplerDescriptor{MaxAnisotropy: 8}).toJS().Get("maxAnisotropy").Int())
	require.Equal(t, 2, (&SurfaceConfiguration{Usage: TextureUsageCopyDst}).toJS().Get("usage").Int())
}

func TestEntryPointDefault(t *testing.T) {
	for name, want := range map[string]string{"": `{}`, "main": `{"entryPoint":"main"}`} {
		stage := &ProgrammableStageDescriptor{EntryPoint: name}
		if got := jsonOf(stage.toJS()); got != want {
			t.Fatalf("got %s, want %s", got, want)
		}
	}
}

func TestLimitsOmitUnset(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxBufferSize = 0
	limits.MaxBindGroups = 5
	require.JSONEq(t, `{"maxBindGroups":5}`, jsonOf(js.ValueOf(limits.toJS())))
}

func TestWholeSizeIsUndefined(t *testing.T) {
	// an object that keeps the arguments of the last call
	var args []js.Value
	record := js.FuncOf(func(_ js.Value, a []js.Value) any {
		args = a
		return js.Global().Get("ArrayBuffer").New(0)
	})
	defer record.Release()
	object := js.ValueOf(map[string]any{"clearBuffer": record, "getMappedRange": record, "mapAsync": record})

	buffer := &Buffer{jsValue: object}
	encoder := &CommandEncoder{jsValue: object}

	check := func(name string, size js.Value, want js.Value) {
		if !size.Equal(want) {
			t.Fatalf("%s: got a size of %s, want %s", name, size, want)
		}
	}

	encoder.ClearBuffer(buffer, 0, WholeSize)
	check("clearBuffer", args[2], js.Undefined())
	encoder.ClearBuffer(buffer, 0, 8)
	check("clearBuffer", args[2], js.ValueOf(8))

	buffer.GetMappedRange(0, WholeMapSize)
	check("getMappedRange", args[1], js.Undefined())
	buffer.GetMappedRange(0, 0)
	check("getMappedRange", args[1], js.ValueOf(0))

	buffer.MapAsync(MapModeRead, 0, uint64(WholeMapSize), func(MapAsyncStatus) {})
	check("mapAsync", args[2], js.Undefined())
}
