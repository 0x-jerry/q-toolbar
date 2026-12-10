// Package platform observes the operating system for text selection: the
// gestures that select text, and the text the app under them has selected.
//
// wire_windows.go wires the Win32, UI Automation and MSAA code in
// internal/platform/windows. Where the platform cannot observe a selection,
// wire_other.go does nothing and the toolbar still opens on the shortcut and
// on clipboard changes.
package platform
