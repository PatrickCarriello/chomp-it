//go:build !windows

package i18n

// systemLocale has nothing to add outside Windows: the environment
// variables are the system's setting.
func systemLocale() string { return "" }
