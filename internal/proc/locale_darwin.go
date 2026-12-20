package proc

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// localeDir holds the locales macOS ships; a LANG naming one missing here is
// ignored by libc, so only names found here are used.
const localeDir = "/usr/share/locale"

// ensureUTF8Locale sets LANG to a UTF-8 locale when Larvyn was started
// without one, which is how macOS opens apps from the Dock or Finder. Every
// terminal and process inherits it. Without it pbcopy reads UTF-8 as Mac
// Roman, so text copied inside a terminal pastes garbled. A locale the user
// set is kept.
func ensureUTF8Locale() {
	for _, name := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if os.Getenv(name) != "" {
			return
		}
	}
	os.Setenv("LANG", utf8Locale(appleLocale()))
}

// appleLocale reads the Mac's language and region (en_US, es_DO@rg=…), the
// setting Terminal.app uses. It runs exec directly because proc.Run waits for
// the shell PATH import, which starts after this.
func appleLocale() string {
	out, err := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLocale").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// utf8Locale turns an AppleLocale value into an installed UTF-8 locale name,
// falling back to en_US.UTF-8 for values with no POSIX match (es_419, en).
func utf8Locale(apple string) string {
	locale, _, _ := strings.Cut(apple, "@")
	name := locale + ".UTF-8"
	if locale != "" {
		if _, err := os.Stat(filepath.Join(localeDir, name)); err == nil {
			return name
		}
	}
	return "en_US.UTF-8"
}
