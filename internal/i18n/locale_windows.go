package i18n

import "golang.org/x/sys/windows"

// systemLocale returns the user's first display language on Windows, such
// as "pt-BR", where the Unix variables are usually not set.
func systemLocale() string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(langs) == 0 {
		return ""
	}
	return langs[0]
}
