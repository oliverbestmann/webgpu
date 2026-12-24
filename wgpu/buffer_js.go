//go:build js

package wgpu

import (
	"syscall/js"

	"github.com/oliverbestmann/webgpu/jsx"
)

// Destroy as described:
// https://gpuweb.github.io/gpuweb/#dom-gpubuffer-destroy
func (g *Buffer) Destroy() {
	g.jsValue.Call("destroy")
}

func (g *Buffer) GetMappedRange(offset, size uint) []byte {
	// TODO(kai): this does not work for writing because it does not get
	//  the actual pointer to the byte data; this is only really
	//  possible with GopherJS.
	var jsSize any = size
	if size == WholeMapSize {
		jsSize = js.Undefined()
	}

	buf := g.jsValue.Call("getMappedRange", offset, jsSize)
	src := js.Global().Get("Uint8ClampedArray").New(buf)
	dst := make([]byte, src.Length())
	js.CopyBytesToGo(dst, src)
	return dst
}

func (p *Buffer) GetSize() uint64 {
	return uint64(p.jsValue.Get("size").Int())
}

func (p *Buffer) GetUsage() BufferUsage {
	return BufferUsage(p.jsValue.Get("usage").Int())
}

// TryMapAsync returns before the buffer is mapped, as on native. Only access the
// mapped range in the callback, or after Device.Poll(true, nil).
func (g *Buffer) TryMapAsync(mode MapMode, offset uint64, size uint64, callback BufferMapCallback) (err error) {
	defer handleJsException(&err)

	// mapAsync will just return a promise
	promise := g.jsValue.Call("mapAsync", uint32(mode), offset, uint64ToJS(size))

	go func() {
		if _, ok := jsx.Await(promise); !ok {
			callback(MapAsyncStatusError)
			return
		}

		callback(MapAsyncStatusSuccess)
	}()

	return
}

func (g *Buffer) TryUnmap() (err error) {
	defer handleJsException(&err)

	g.jsValue.Call("unmap")
	return
}
