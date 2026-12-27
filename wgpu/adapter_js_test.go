package wgpu

import (
	"syscall/js"
	"testing"
	"time"
)

func TestAdapterGetInfo(t *testing.T) {
	for _, tc := range []struct {
		name    string
		adapter string
		want    AdapterInfo
	}{
		{"no info", `({})`, AdapterInfo{AdapterType: AdapterTypeUnknown, BackendType: BackendTypeWebGPU}},
		{"a GPU", `({info: {vendor: "amd", architecture: "rdna-2", device: "", description: "", isFallbackAdapter: false}})`,
			AdapterInfo{Vendor: "amd", Architecture: "rdna-2", AdapterType: AdapterTypeUnknown, BackendType: BackendTypeWebGPU}},
		{"a fallback adapter", `({info: {vendor: "google", architecture: "swiftshader", isFallbackAdapter: true}})`,
			AdapterInfo{Vendor: "google", Architecture: "swiftshader", AdapterType: AdapterTypeCPU, BackendType: BackendTypeWebGPU}},
		{"a fallback adapter of an older browser", `({isFallbackAdapter: true, info: {vendor: "google"}})`,
			AdapterInfo{Vendor: "google", AdapterType: AdapterTypeCPU, BackendType: BackendTypeWebGPU}},
	} {
		a := &Adapter{jsValue: js.Global().Call("eval", tc.adapter)}
		if got := a.GetInfo(); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestDeviceLostCallback(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		want         DeviceLostReason
	}{
		{"destroyed", `"destroyed"`, DeviceLostReasonDestroyed},
		{"lost", `"unknown"`, DeviceLostReasonUnknown},
		{"a reason this package does not know", `"stolen"`, DeviceLostReasonUnknown},
	} {
		adapter := &Adapter{jsValue: js.Global().Call("eval", `({
			requestDevice: () => Promise.resolve({
				lost: new Promise(resolve => setTimeout(() => resolve({reason: `+tc.reason+`, message: "gone"}), 5)),
			}),
		})`)}
		type lost struct {
			reason  DeviceLostReason
			message string
		}
		got := make(chan lost, 1)
		_, err := adapter.RequestDevice(&DeviceDescriptor{DeviceLostCallback: func(reason DeviceLostReason, message string) {
			got <- lost{reason, message}
		}})
		if err != nil {
			t.Fatal(err)
		}
		select {
		case l := <-got:
			if l.reason != tc.want || l.message != "gone" {
				t.Errorf("%s: lost with %v %q, want %v %q", tc.name, l.reason, l.message, tc.want, "gone")
			}
		case <-time.After(time.Second):
			t.Errorf("%s: the callback did not run", tc.name)
		}
	}

	// Without a callback nothing waits for the device to be lost.
	adapter := &Adapter{jsValue: js.Global().Call("eval", `({requestDevice: () => Promise.resolve({})})`)}
	if _, err := adapter.RequestDevice(nil); err != nil {
		t.Fatal(err)
	}
}
