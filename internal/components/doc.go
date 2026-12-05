// Package components holds the app's own widgets.
//
// A component is a struct of its properties and a Render method with a
// value receiver that builds one Element for the current frame:
//
//	components.SectionTitle{Text: "General"}.Render(c)
//
// Render never stores an Element or a *ui.Context. Mutable state lives in
// the feature controller; a component points at it or calls back. Labels
// arrive already translated.
package components
