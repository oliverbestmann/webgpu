package wgpu

import (
	"syscall/js"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestErrorNamesExportedMethod(t *testing.T) {
	// calling a method that does not exist throws
	texture := &Texture{jsValue: js.Global().Get("Object").New()}

	_, err := texture.TryCreateView(nil)
	require.ErrorContains(t, err, "wgpu.(*Texture).TryCreateView: ")

	_, err = texture.TryCreateView(&TextureViewDescriptor{Label: "test"})
	require.ErrorContains(t, err, "wgpu.(*Texture).TryCreateView: ")

	surface := &Surface{jsValue: texture.jsValue}
	current, err := surface.TryGetCurrentTexture()
	require.ErrorContains(t, err, "wgpu.(*Surface).TryGetCurrentTexture: ")
	require.Nil(t, current.Texture)
}
