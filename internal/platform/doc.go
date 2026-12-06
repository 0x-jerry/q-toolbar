// Package platform observes the operating system for text selection: the mouse
// gestures that select text, and the text the focused window has selected.
//
// wire_windows.go wires the Win32 and UI Automation code in
// internal/platform/windows. Where the platform cannot observe a selection,
// wire_other.go does nothing and the toolbar still opens on the shortcut and
// on clipboard changes.
package platform
