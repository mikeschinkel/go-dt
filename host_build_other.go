//go:build !windows

package dt

// hostWindowsBuild returns zero, because the program is not running on Windows.
func hostWindowsBuild() WindowsBuild {
	return 0
}
