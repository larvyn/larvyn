//go:build !darwin

package proc

// ensureUTF8Locale is a no-op off macOS: Linux desktop sessions pass LANG to
// apps, and Windows terminals don't use it for the clipboard.
func ensureUTF8Locale() {}
