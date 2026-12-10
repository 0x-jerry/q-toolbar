//go:build !windows

package platform

// Start does nothing where text selection cannot be observed.
func Start(func(string)) {}

// SetSelectionEvents does nothing where selections cannot be observed.
func SetSelectionEvents(bool) {}

// SetGesture does nothing where the mouse cannot be observed.
func SetGesture(bool) {}

// OnRelease does nothing where the mouse cannot be observed.
func OnRelease(func(MouseRelease)) {}
