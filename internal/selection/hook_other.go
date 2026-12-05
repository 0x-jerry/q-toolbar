//go:build !windows

package selection

// Start does nothing where text selection cannot be observed.
func Start(func(string)) {}

// OnRelease does nothing where the mouse cannot be observed.
func OnRelease(func(MouseRelease)) {}
