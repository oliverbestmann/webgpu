//go:build js

package wgpu

import (
	"fmt"
	"syscall/js"

	"github.com/oliverbestmann/webgpu/jsx"
)

func (g *Adapter) RequestDevice(descriptor *DeviceDescriptor) (*Device, error) {
	desc := js.Undefined()
	if descriptor != nil {
		desc = descriptor.toJS()
		if descriptor.RequiredLimits != nil {
			// requestDevice rejects limits the browser does not know about,
			// so only pass those that are present in the adapter limits.
			limits := descriptor.RequiredLimits.toJS()
			al := g.jsValue.Get("limits")
			for k := range limits {
				if al.Get(k).IsUndefined() {
					delete(limits, k)
				}
			}
			desc.Set("requiredLimits", limits)
		}
	}
	promise := g.jsValue.Call("requestDevice", desc)

	device, ok := jsx.Await(promise)
	if !ok {
		return nil, fmt.Errorf("failed to request device: %s", rejectionReason(device))
	}
	if !device.Truthy() {
		return nil, fmt.Errorf("failed to request device: no WebGPU device available")
	}
	if descriptor != nil && descriptor.DeviceLostCallback != nil {
		watchLost(device.Get("lost"), descriptor.DeviceLostCallback)
	}
	return &Device{jsValue: device}, nil
}

// watchLost calls callback once the promise lost of a GPUDevice settles: the
// browser lost the device, as when the GPU process crashes or the driver resets
// it, or the device was destroyed. The callback runs on its own goroutine, as the
// callbacks of MapAsync do, so it may block.
func watchLost(lost js.Value, callback DeviceLostCallback) {
	go func() {
		info, ok := jsx.Await(lost)
		if !ok {
			return // lost never rejects.
		}
		reason, ok := enumFromJS[DeviceLostReason](info.Get("reason").String())
		if !ok {
			reason = DeviceLostReasonUnknown
		}
		callback(reason, info.Get("message").String())
	}()
}

// GetInfo returns what the browser tells of the adapter: often little, to
// prevent fingerprinting. A fallback adapter, a software one like SwiftShader,
// is of type AdapterTypeCPU, as natively. Browsers do not tell discrete from
// integrated GPUs: any other adapter is of type AdapterTypeUnknown.
func (g *Adapter) GetInfo() AdapterInfo {
	result := AdapterInfo{AdapterType: AdapterTypeUnknown, BackendType: BackendTypeWebGPU}
	if g.jsValue.Get("isFallbackAdapter").Truthy() { // Older browsers tell it here.
		result.AdapterType = AdapterTypeCPU
	}
	info := g.jsValue.Get("info")
	if !info.Truthy() {
		return result
	}
	str := func(name string) string {
		if v := info.Get(name); v.Type() == js.TypeString {
			return v.String()
		}
		return ""
	}
	result.Vendor = str("vendor")
	result.Architecture = str("architecture")
	result.Device = str("device")
	result.Description = str("description")
	if info.Get("isFallbackAdapter").Truthy() {
		result.AdapterType = AdapterTypeCPU
	}
	return result
}

func (g *Adapter) GetLimits() Limits {
	return limitsFromJS(g.jsValue.Get("limits"))
}

// GetFeatures as described:
// https://gpuweb.github.io/gpuweb/#dom-gpuadapter-features
func (g *Adapter) GetFeatures() []FeatureName {
	return featuresFromJS(g.jsValue.Get("features"))
}

// featuresFromJS converts a GPUSupportedFeatures set, skipping features this
// package does not know.
func featuresFromJS(set js.Value) []FeatureName {
	names := js.Global().Get("Array").Call("from", set)

	features := make([]FeatureName, 0, names.Length())
	for i := range names.Length() {
		if feature, ok := enumFromJS[FeatureName](names.Index(i).String()); ok {
			features = append(features, feature)
		}
	}

	return features
}

func (g *Adapter) HasFeature(name FeatureName) bool {
	hasFeature := g.jsValue.Get("features").Call("has", name.String())
	return hasFeature.Bool()
}
