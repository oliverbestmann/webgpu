package lib

/*
#cgo freebsd,amd64 LDFLAGS: -L${SRCDIR}/amd64 -lwgpu_native
#cgo freebsd,arm64 LDFLAGS: -L${SRCDIR}/arm64 -lwgpu_native
#cgo freebsd LDFLAGS: -lm -lpthread
*/
import "C"
