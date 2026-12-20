package proc

import (
	"os"
	"testing"
)

func clearLocale(t *testing.T) {
	for _, name := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
}

func TestASessionWithoutALocaleGetsAUTF8One(t *testing.T) {
	clearLocale(t)

	ensureUTF8Locale()

	got := os.Getenv("LANG")
	if got == "" {
		t.Fatal("LANG was not set")
	}
	if got != utf8Locale(appleLocale()) {
		t.Fatalf("LANG = %q, want the Mac's own locale %q", got, utf8Locale(appleLocale()))
	}
}

func TestALocaleTheUserSetIsKept(t *testing.T) {
	for _, name := range []string{"LANG", "LC_ALL", "LC_CTYPE"} {
		t.Run(name, func(t *testing.T) {
			clearLocale(t)
			os.Setenv(name, "es_DO.UTF-8")

			ensureUTF8Locale()

			if got := os.Getenv(name); got != "es_DO.UTF-8" {
				t.Fatalf("%s was changed to %q", name, got)
			}
			if name != "LANG" && os.Getenv("LANG") != "" {
				t.Fatalf("LANG was set to %q although %s was set", os.Getenv("LANG"), name)
			}
		})
	}
}

func TestAppleLocalesMapToInstalledUTF8Locales(t *testing.T) {
	cases := map[string]string{
		"en_US":           "en_US.UTF-8",
		"es_ES@rg=dozzzz": "es_ES.UTF-8",
		"es_419":          "en_US.UTF-8",
		"en":              "en_US.UTF-8",
		"":                "en_US.UTF-8",
	}
	for apple, want := range cases {
		if got := utf8Locale(apple); got != want {
			t.Errorf("utf8Locale(%q) = %q, want %q", apple, got, want)
		}
	}
}
