//go:build js

package main

import (
	"syscall/js"
	"time"

	"github.com/oliverbestmann/webgpu/wgpu"
)

type window struct {
	canvas js.Value
}

func (w window) GetSize() (int, int) {
	// the size on the page, any other size would stretch the picture
	return w.canvas.Get("clientWidth").Int(), w.canvas.Get("clientHeight").Int()
}

func main() {
	document := js.Global().Get("document")
	canvas := document.Call("createElement", "canvas")
	document.Get("body").Call("appendChild", canvas)

	// dvh is the height next to the address bar on phones, vh is behind it
	canvas.Set("style", "width:100vw; height:100vh; height:100dvh")

	w := &window{canvas: canvas}
	width, height := w.GetSize()
	canvas.Set("width", width)
	canvas.Set("height", height)

	s, err := InitState(w, &wgpu.SurfaceDescriptor{Canvas: canvas})
	if err != nil {
		panic(err)
	}
	defer s.Destroy()
	ticker := time.NewTicker(time.Second / 30)
	for range ticker.C {
		s.Render()
	}
}
