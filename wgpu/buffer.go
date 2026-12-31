//go:build !js

package wgpu

/*
#include "gen_wgpu_wrappers.h"
#include "callbacks.h"
*/
import "C"
import (
	"runtime"
	"unsafe"
	"weak"
)

func (p *Buffer) Destroy() {
	C.wgpuBufferDestroy(p.use().ref)
	runtime.KeepAlive(p)
}

// GetMappedRange returns the mapped memory itself, not a copy. The slice does not keep
// the buffer reachable: do not use it after the buffer was unmapped, released, or
// garbage collected.
func (p *Buffer) GetMappedRange(offset, size uint) []byte {
	defer runtime.KeepAlive(p)

	if size == WholeMapSize {
		size = uint(p.GetSize()) - offset
	}

	buf := C.wgpuBufferGetMappedRange(p.use().ref, C.size_t(offset), C.size_t(size))
	if size == 0 {
		// wgpu-core maps an empty range to a dangling pointer (0x1), which the Go
		// runtime aborts on when it copies a stack that holds it.
		return nil
	}

	return unsafe.Slice((*byte)(buf), size)
}

func (p *Buffer) GetSize() uint64 {
	defer runtime.KeepAlive(p)

	return uint64(C.wgpuBufferGetSize(p.use().ref))
}

func (p *Buffer) GetUsage() BufferUsage {
	defer runtime.KeepAlive(p)

	return BufferUsage(C.wgpuBufferGetUsage(p.use().ref))
}

//export gowebgpu_buffer_map_callback_go
func gowebgpu_buffer_map_callback_go(status C.WGPUMapAsyncStatus, userdata unsafe.Pointer) {
	handle := lookupHandle(userdata)
	defer handle.Delete()

	cb, ok := handle.Value().(BufferMapCallback)
	if ok {
		cb(MapAsyncStatus(status))
	}
}

func (p *Buffer) TryMapAsync(mode MapMode, offset uint64, size uint64, callback BufferMapCallback) error {
	defer runtime.KeepAlive(p)

	// wgpu 31 can report success for a buffer that was released in the meantime. The
	// pointer is weak, so a pending callback does not keep the buffer alive.
	state, generation := weak.Make(p.use()), p.generation
	callbackHandle := newHandle(BufferMapCallback(func(status MapAsyncStatus) {
		s := state.Value()
		if status == MapAsyncStatusSuccess && (s == nil || s.generation.Load() != generation) {
			status = MapAsyncStatusAborted
		}
		callback(status)
	}))

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuBufferMapAsync(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
		C.WGPUMapMode(mode),
		C.size_t(offset),
		C.size_t(size),
		C.WGPUBufferMapCallbackInfo{
			mode:      C.WGPUCallbackMode_AllowSpontaneous,
			callback:  C.WGPUBufferMapCallback(C.gowebgpu_buffer_map_callback_c),
			userdata1: callbackHandle.ToPointer(),
		},
	)

	return errh.ToError()
}

func (p *Buffer) TryUnmap() error {
	defer runtime.KeepAlive(p)

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuBufferUnmap(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
	)

	return errh.ToError()
}
