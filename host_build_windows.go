package dt

import (
	"syscall"
	"unsafe"
)

var procRtlGetVersion = syscall.NewLazyDLL("ntdll.dll").NewProc("RtlGetVersion")

// osVersionInfo is Windows's OSVERSIONINFOW struct.
type osVersionInfo struct {
	size         uint32
	majorVersion uint32
	minorVersion uint32
	buildNumber  uint32
	platformID   uint32
	csdVersion   [128]uint16
}

// hostWindowsBuild returns the build number of the running Windows, or zero
// when Windows does not report one. It asks RtlGetVersion because GetVersionEx
// reports an older version to a program whose manifest does not name the
// running one.
func hostWindowsBuild() (build WindowsBuild) {
	var status uintptr
	var info osVersionInfo

	info.size = uint32(unsafe.Sizeof(info))
	err := procRtlGetVersion.Find()
	if err != nil {
		goto end
	}
	// The call's error is the thread's last error, which RtlGetVersion does
	// not set. It reports failure only through its status, zero for success.
	status, _, _ = procRtlGetVersion.Call(uintptr(unsafe.Pointer(&info)))
	if status != 0 {
		goto end
	}
	build = WindowsBuild(info.buildNumber)
end:
	return build
}
