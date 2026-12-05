//go:build !windows

package selection

// Start does nothing where text selection cannot be observed.
func Start(func(string)) {}
