//go:build !js

package wgpu

// #include "gen_wgpu_wrappers.h"
import "C"
import (
	"cmp"
	"errors"
	"runtime"
)

type ComputePassDescriptor struct {
	Label           string
	TimestampWrites *PassTimestampWrites
}

// cPassTimestampWrites returns a struct that refers to the query set, the caller must
// keep w alive until the C call returned.
func cPassTimestampWrites(w *PassTimestampWrites) (*C.WGPUPassTimestampWrites, func()) {
	if w == nil || w.QuerySet == nil {
		return nil, func() {}
	}
	writes := callocOne[C.WGPUPassTimestampWrites]()
	writes.querySet = w.QuerySet.use().ref
	writes.beginningOfPassWriteIndex = C.uint32_t(w.BeginningOfPassWriteIndex)
	writes.endOfPassWriteIndex = C.uint32_t(w.EndOfPassWriteIndex)
	return writes, func() { free(writes) }
}

//go:noinline
func (p *CommandEncoder) initComputePass(pass *ComputePassEncoder, descriptor *ComputePassDescriptor) {
	defer runtime.KeepAlive(p)
	defer runtime.KeepAlive(descriptor)

	var desc C.WGPUComputePassDescriptor

	if descriptor != nil {
		label := stringViewOf(descriptor.Label)
		defer label.Release()
		desc.label = label.ToC()

		timestampWrites, release := cPassTimestampWrites(descriptor.TimestampWrites)
		defer release()
		desc.timestampWrites = timestampWrites
	}

	ref := C.wgpuCommandEncoderBeginComputePass(p.use().ref, &desc)
	if ref == nil {
		err := errors.New("failed to acquire ComputePassEncoder")
		panic(wrap(err, ""))
	}

	C.wgpuDeviceAddRef(p.use().device)
	pass.init(ref, p.use().device)
}

//go:noinline
func (p *CommandEncoder) initRenderPass(pass *RenderPassEncoder, descriptor *RenderPassDescriptor) error {
	defer runtime.KeepAlive(p)
	defer runtime.KeepAlive(descriptor)

	var desc C.WGPURenderPassDescriptor

	if descriptor != nil {
		label := stringViewOf(descriptor.Label)
		defer label.Release()
		desc.label = label.ToC()

		colorAttachmentCount := len(descriptor.ColorAttachments)
		if colorAttachmentCount > 0 {
			colorAttachments, colorAttachmentsSlice := callocSlice[C.WGPURenderPassColorAttachment](colorAttachmentCount)
			defer free(colorAttachments)

			for i, v := range descriptor.ColorAttachments {
				colorAttachment := C.WGPURenderPassColorAttachment{
					loadOp:     C.WGPULoadOp(v.LoadOp),
					storeOp:    C.WGPUStoreOp(v.StoreOp),
					depthSlice: C.WGPU_DEPTH_SLICE_UNDEFINED,
					clearValue: C.WGPUColor{
						r: C.double(v.ClearValue.R),
						g: C.double(v.ClearValue.G),
						b: C.double(v.ClearValue.B),
						a: C.double(v.ClearValue.A),
					},
				}
				if v.View != nil {
					colorAttachment.view = v.View.use().ref
				}
				if v.ResolveTarget != nil {
					colorAttachment.resolveTarget = v.ResolveTarget.use().ref
				}

				colorAttachmentsSlice[i] = colorAttachment
			}

			desc.colorAttachmentCount = C.size_t(colorAttachmentCount)
			desc.colorAttachments = colorAttachments
		}

		if descriptor.DepthStencilAttachment != nil {
			depthStencilAttachment := callocOne[C.WGPURenderPassDepthStencilAttachment]()
			defer free(depthStencilAttachment)

			if descriptor.DepthStencilAttachment.View != nil {
				depthStencilAttachment.view = descriptor.DepthStencilAttachment.View.use().ref
			}
			depthStencilAttachment.depthLoadOp = C.WGPULoadOp(descriptor.DepthStencilAttachment.DepthLoadOp)
			depthStencilAttachment.depthStoreOp = C.WGPUStoreOp(descriptor.DepthStencilAttachment.DepthStoreOp)
			depthStencilAttachment.depthClearValue = C.float(descriptor.DepthStencilAttachment.DepthClearValue)
			depthStencilAttachment.depthReadOnly = cBool(descriptor.DepthStencilAttachment.DepthReadOnly)
			depthStencilAttachment.stencilLoadOp = C.WGPULoadOp(descriptor.DepthStencilAttachment.StencilLoadOp)
			depthStencilAttachment.stencilStoreOp = C.WGPUStoreOp(descriptor.DepthStencilAttachment.StencilStoreOp)
			depthStencilAttachment.stencilClearValue = C.uint32_t(descriptor.DepthStencilAttachment.StencilClearValue)
			depthStencilAttachment.stencilReadOnly = cBool(descriptor.DepthStencilAttachment.StencilReadOnly)

			desc.depthStencilAttachment = depthStencilAttachment
		}

		timestampWrites, release := cPassTimestampWrites(descriptor.TimestampWrites)
		defer release()
		desc.timestampWrites = timestampWrites
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuCommandEncoderBeginRenderPass(p.use().device, errh.ToPointer(), p.use().ref, &desc)
	if err := errh.ToError(); err != nil {
		C.wgpuRenderPassEncoderRelease(ref)
		return err
	}

	C.wgpuDeviceAddRef(p.use().device)
	pass.init(ref, p.use().device)

	return nil
}

// TryClearBuffer fills the range with zeros. Use WholeSize to clear the rest
// of the buffer. A size of 0 does nothing.
func (p *CommandEncoder) TryClearBuffer(buffer *Buffer, offset uint64, size uint64) error {
	if size == 0 {
		// wgpu-native aborts the process on a size of 0
		return nil
	}

	defer runtime.KeepAlive(p)
	defer runtime.KeepAlive(buffer)

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuCommandEncoderClearBuffer(
		p.use().device,
		errh.errStr,
		p.use().ref,
		buffer.use().ref,
		C.uint64_t(offset),
		C.uint64_t(size),
	)

	return errh.ToError()
}

func (p *CommandEncoder) TryCopyBufferToBuffer(source *Buffer, sourceOffset uint64, destination *Buffer, destinationOffset uint64, size uint64) error {
	defer runtime.KeepAlive(p)
	defer runtime.KeepAlive(source)
	defer runtime.KeepAlive(destination)

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuCommandEncoderCopyBufferToBuffer(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
		source.use().ref,
		C.uint64_t(sourceOffset),
		destination.use().ref,
		C.uint64_t(destinationOffset),
		C.uint64_t(size),
	)

	return errh.ToError()
}

func (l TexelCopyBufferLayout) toC() C.WGPUTexelCopyBufferLayout {
	return C.WGPUTexelCopyBufferLayout{
		offset:       C.uint64_t(l.Offset),
		bytesPerRow:  C.uint32_t(cmp.Or(l.BytesPerRow, CopyStrideUndefined)),
		rowsPerImage: C.uint32_t(cmp.Or(l.RowsPerImage, CopyStrideUndefined)),
	}
}

func (p *CommandEncoder) TryCopyBufferToTexture(source *TexelCopyBufferInfo, destination *TexelCopyTextureInfo, copySize *Extent3D) error {
	defer runtime.KeepAlive(p)
	defer runtime.KeepAlive(source)
	defer runtime.KeepAlive(destination)

	var src C.WGPUTexelCopyBufferInfo
	if source != nil {
		if source.Buffer != nil {
			src.buffer = source.Buffer.use().ref
		}
		src.layout = source.Layout.toC()
	}

	var dst C.WGPUTexelCopyTextureInfo
	if destination != nil {
		dst = C.WGPUTexelCopyTextureInfo{
			mipLevel: C.uint32_t(destination.MipLevel),
			origin: C.WGPUOrigin3D{
				x: C.uint32_t(destination.Origin.X),
				y: C.uint32_t(destination.Origin.Y),
				z: C.uint32_t(destination.Origin.Z),
			},
			aspect: C.WGPUTextureAspect(destination.Aspect),
		}
		if destination.Texture != nil {
			dst.texture = destination.Texture.use().ref
		}
	}

	var cpySize C.WGPUExtent3D
	if copySize != nil {
		cpySize = C.WGPUExtent3D{
			width:              C.uint32_t(copySize.Width),
			height:             C.uint32_t(copySize.Height),
			depthOrArrayLayers: C.uint32_t(copySize.DepthOrArrayLayers),
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuCommandEncoderCopyBufferToTexture(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
		&src,
		&dst,
		&cpySize,
	)

	return errh.ToError()
}

func (p *CommandEncoder) TryCopyTextureToBuffer(source *TexelCopyTextureInfo, destination *TexelCopyBufferInfo, copySize *Extent3D) error {
	defer runtime.KeepAlive(p)
	defer runtime.KeepAlive(source)
	defer runtime.KeepAlive(destination)

	var src C.WGPUTexelCopyTextureInfo
	if source != nil {
		src = C.WGPUTexelCopyTextureInfo{
			mipLevel: C.uint32_t(source.MipLevel),
			origin: C.WGPUOrigin3D{
				x: C.uint32_t(source.Origin.X),
				y: C.uint32_t(source.Origin.Y),
				z: C.uint32_t(source.Origin.Z),
			},
			aspect: C.WGPUTextureAspect(source.Aspect),
		}
		if source.Texture != nil {
			src.texture = source.Texture.use().ref
		}
	}

	var dst C.WGPUTexelCopyBufferInfo
	if destination != nil {
		if destination.Buffer != nil {
			dst.buffer = destination.Buffer.use().ref
		}
		dst.layout = destination.Layout.toC()
	}

	var cpySize C.WGPUExtent3D
	if copySize != nil {
		cpySize = C.WGPUExtent3D{
			width:              C.uint32_t(copySize.Width),
			height:             C.uint32_t(copySize.Height),
			depthOrArrayLayers: C.uint32_t(copySize.DepthOrArrayLayers),
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuCommandEncoderCopyTextureToBuffer(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
		&src,
		&dst,
		&cpySize,
	)

	return errh.ToError()
}

func (p *CommandEncoder) TryCopyTextureToTexture(source *TexelCopyTextureInfo, destination *TexelCopyTextureInfo, copySize *Extent3D) error {
	defer runtime.KeepAlive(p)
	defer runtime.KeepAlive(source)
	defer runtime.KeepAlive(destination)

	var src C.WGPUTexelCopyTextureInfo
	if source != nil {
		src = C.WGPUTexelCopyTextureInfo{
			mipLevel: C.uint32_t(source.MipLevel),
			origin: C.WGPUOrigin3D{
				x: C.uint32_t(source.Origin.X),
				y: C.uint32_t(source.Origin.Y),
				z: C.uint32_t(source.Origin.Z),
			},
			aspect: C.WGPUTextureAspect(source.Aspect),
		}
		if source.Texture != nil {
			src.texture = source.Texture.use().ref
		}
	}

	var dst C.WGPUTexelCopyTextureInfo
	if destination != nil {
		dst = C.WGPUTexelCopyTextureInfo{
			mipLevel: C.uint32_t(destination.MipLevel),
			origin: C.WGPUOrigin3D{
				x: C.uint32_t(destination.Origin.X),
				y: C.uint32_t(destination.Origin.Y),
				z: C.uint32_t(destination.Origin.Z),
			},
			aspect: C.WGPUTextureAspect(destination.Aspect),
		}
		if destination.Texture != nil {
			dst.texture = destination.Texture.use().ref
		}
	}

	var cpySize C.WGPUExtent3D
	if copySize != nil {
		cpySize = C.WGPUExtent3D{
			width:              C.uint32_t(copySize.Width),
			height:             C.uint32_t(copySize.Height),
			depthOrArrayLayers: C.uint32_t(copySize.DepthOrArrayLayers),
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuCommandEncoderCopyTextureToTexture(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
		&src,
		&dst,
		&cpySize,
	)

	return errh.ToError()
}

//go:noinline
func (p *CommandEncoder) initCommandBuffer(commands *CommandBuffer, descriptor *CommandBufferDescriptor) error {
	defer runtime.KeepAlive(p)

	var desc *C.WGPUCommandBufferDescriptor

	if descriptor != nil && descriptor.Label != "" {
		label := C.CString(descriptor.Label)
		defer free(label)

		desc = &C.WGPUCommandBufferDescriptor{
			label: C.WGPUStringView{data: label, length: C.WGPU_STRLEN},
		}
	}

	errh := acquireErrorCallback()
	defer errh.Done()

	ref := C.go_wgpuCommandEncoderFinish(
		p.use().device,
		errh.errStr,
		p.use().ref,
		desc,
	)
	p.Release()

	if err := errh.ToError(); err != nil {
		C.wgpuCommandBufferRelease(ref)
		return err
	}

	commands.init(ref)

	return nil
}

func (p *CommandEncoder) TryInsertDebugMarker(markerLabel string) error {
	defer runtime.KeepAlive(p)

	label := stringViewOf(markerLabel)
	defer label.Release()

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuCommandEncoderInsertDebugMarker(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
		label.ToC(),
	)

	return errh.ToError()
}

func (p *CommandEncoder) TryPopDebugGroup() error {
	defer runtime.KeepAlive(p)

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuCommandEncoderPopDebugGroup(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
	)

	return errh.ToError()
}

func (p *CommandEncoder) TryPushDebugGroup(groupLabel string) error {
	defer runtime.KeepAlive(p)

	errh := acquireErrorCallback()
	defer errh.Done()

	label := stringViewOf(groupLabel)
	defer label.Release()
	labelC := label.ToC()

	C.go_wgpuCommandEncoderPushDebugGroup(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
		labelC,
	)

	return errh.ToError()
}

func (p *CommandEncoder) TryResolveQuerySet(querySet *QuerySet, firstQuery uint32, queryCount uint32, destination *Buffer, destinationOffset uint64) error {
	defer runtime.KeepAlive(p)
	defer runtime.KeepAlive(querySet)
	defer runtime.KeepAlive(destination)

	errh := acquireErrorCallback()
	defer errh.Done()

	C.go_wgpuCommandEncoderResolveQuerySet(
		p.use().device,
		errh.ToPointer(),
		p.use().ref,
		querySet.use().ref,
		C.uint32_t(firstQuery),
		C.uint32_t(queryCount),
		destination.use().ref,
		C.uint64_t(destinationOffset),
	)

	return errh.ToError()
}
