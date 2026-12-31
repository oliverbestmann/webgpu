[![Go Reference](https://pkg.go.dev/badge/github.com/oliverbestmann/webgpu/wgpu.svg)](https://pkg.go.dev/github.com/oliverbestmann/webgpu/wgpu)
![CI workflow](https://github.com/oliverbestmann/webgpu/actions/workflows/ci.yml/badge.svg)

# WebGPU

Current upstream version: v31.0.1.0-cogent.1

Go bindings for WebGPU, a cross-platform, safe graphics API.

It runs natively using [wgpu-native](https://github.com/gfx-rs/wgpu-native) on Vulkan, Metal, D3D12 and OpenGL ES. As
there is still no cgo for wasm, wasm/web builds with `GOOS=js` are using the browser WebGPU interface directly.
Native builds need cgo.

In the browser, `Queue.WriteBuffer` and `Queue.WriteTexture` copy the data into a JavaScript array first. To avoid
that copy, expose the instantiated module as a global `wasm` variable before calling `go.run`:

```js
let wasm;
wasm = await WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject);
go.run(wasm.instance);
```

`MapAsync` and `OnSubmittedWorkDone` return at once and run their callback later. Read a mapped buffer in the callback,
or after `Device.Poll(true, nil)`, which waits for the submitted work and the callbacks. This works the same on native
and in the browser.

In the browser, `RequestAdapter`, `RequestDevice` and `Device.Poll(true, nil)` block until the browser has finished the
operation. Never call them directly in a JavaScript callback created with `js.FuncOf`, such as a `requestAnimationFrame`
callback. The browser can only finish the operation after the callback has returned, so the program deadlocks. Start a
goroutine instead:

```go
frame := js.FuncOf(func(js.Value, []js.Value) any {
	go render()
	return nil
})
js.Global().Call("requestAnimationFrame", frame)
```

The texture returned by `Surface.GetCurrentTexture` is only valid during the current frame. Submit the work that renders
to it before you call a function that blocks.

This fork enhances the API by introducing garbage collection for types returned by WebGPU, preventing object leaks when
`Release()` is not called, thus mirroring browser/JavaScript WebGPU behavior.

For more information, see:

- [WebGPU](https://gpuweb.github.io/gpuweb/)
- [WGSL](https://gpuweb.github.io/gpuweb/wgsl/)
- [webgpu-native](https://github.com/webgpu-native/webgpu-headers)

The included static libraries are downloaded from the [cogentcore fork](https://github.com/cogentcore/wgpu-native) of
wgpu-native.

## Building

You might need to have dependencies installed. For debian/ubuntu, you can do
```sh
apt install -y libegl1-mesa-dev mesa-vulkan-drivers \
    libasound2-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev \
    libxkbcommon-dev libwayland-dev
```

For FreeBSD, you need the Vulkan loader and a driver:
```sh
pkg install vulkan-loader mesa-dri
```

### iOS

Apps must link the CoreGraphics framework, in addition to the frameworks they already need for wgpu-native.

### iOS simulator

With `GOOS=ios`, the libraries are for iOS devices on arm64, and for the iOS simulator on amd64 (Intel Macs).
To build for the iOS simulator on Apple silicon (arm64), add the `iossimulator` build tag, with the
iOS simulator SDK, for example:
```sh
SDK=$(xcrun --sdk iphonesimulator --show-sdk-path)
FLAGS="-isysroot $SDK -mios-simulator-version-min=13.0 -arch arm64"
GOOS=ios GOARCH=arm64 CGO_ENABLED=1 CC="$(xcrun --sdk iphonesimulator -f clang)" \
    CGO_CFLAGS="$FLAGS" CGO_LDFLAGS="$FLAGS" go build -tags iossimulator .
```

## Error handling

Error handling in this library is intentionally designed to use panics for most WebGPU-related validation errors. This
decision is made to simplify GPU programming by immediately highlighting programming mistakes, similar to how `arr[idx]`
panics in Go. Many of these errors are validation-related and considered "programmer errors" rather than "expected" or
"user errors", where graceful error handling is less applicable. For example passing the wrong `TextureFormat` to a pipeline,
or setting the `SampleCount` of a texture. However, this approach does not affect methods that can
genuinely fail, such as `RequestAdapter`.

If maintaining panic-free code is essential for your needs, there exists a
`Try` variant for most methods, such as `TryWriteBuffer(...) error`, which allows you to handle errors without panics.

### WASM

Error handling in the browser's WebGPU implementation is often asynchronous. For instance, an invalid WGSL shader file will not immediately return an error or throw an exception from `CreateShaderModule`. Some errors do cause synchronous exceptions, such as missing required properties. This library attempts to address these by catching synchronous exceptions in `Try` methods, but some validation errors, like an invalid `usage` attribute for buffer creation, might be missed.

## Prebuild libraries

This repository uses prebuild libraries provided by `wgpu-native`. All libraries combined are more than 512mb in size,
which is more than `go get` allows in a single library. This is an "opinionated limit" by golang which is not configurable.

To work around that, libraries for the different systems are split into branches. An example is here:
https://github.com/oliverbestmann/webgpu/tree/libs-linux/libs-linux

The `update-wgpu.sh` script updates all those branches and updates the go.mod file to pull the prebuild libraries as
dependencies in.

## Examples

You can find some examples in the examples directory: https://github.com/oliverbestmann/webgpu/tree/main/examples

## Special thanks

This is a fork of [cogentcore/webgpu/](https://github.com/cogentcore/webgpu/). Thanks to them for the work they put into
WebGPU for Go.
