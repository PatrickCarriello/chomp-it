package i18n

import (
	"regexp"
	"slices"
	"testing"
)

var verb = regexp.MustCompile(`%[a-z]`)

// Every language must have exactly the English keys, with the same fmt verbs
// in the same order, so no text is missing or breaks when formatted.
func TestCatalogsMatchEnglish(t *testing.T) {
	en := catalogs[Fallback]
	if len(en) == 0 {
		t.Fatal("English catalog missing")
	}
	for lang, m := range catalogs {
		for k, v := range en {
			got, ok := m[k]
			if !ok {
				t.Errorf("%s: missing key %q", lang, k)
				continue
			}
			if a, b := verb.FindAllString(v, -1), verb.FindAllString(got, -1); !slices.Equal(a, b) {
				t.Errorf("%s: %q has verbs %v, English has %v", lang, k, b, a)
			}
		}
		for k := range m {
			if _, ok := en[k]; !ok {
				t.Errorf("%s: extra key %q", lang, k)
			}
		}
	}
}

func TestT(t *testing.T) {
	c := New("pt")
	if got := c.T("play.remaining", 3); got != "Casas restantes: 3" {
		t.Errorf("T = %q", got)
	}
	if got := c.T("no.such.key"); got != "no.such.key" {
		t.Errorf("missing key = %q", got)
	}
	if New("xx").Lang() != Fallback {
		t.Error("unknown language did not fall back")
	}
}

func TestDetect(t *testing.T) {
	cases := []struct{ all, msgs, lang, want string }{
		{"", "", "pt_BR.UTF-8", "pt"},
		{"", "", "en_US.UTF-8", "en"},
		{"", "", "xx_YY", Fallback},
		{"", "", "", Fallback},
		{"", "pt_PT", "en_US", "pt"},
		{"C", "pt_BR", "pt_BR", Fallback},
	}
	for _, c := range cases {
		t.Setenv("LC_ALL", c.all)
		t.Setenv("LC_MESSAGES", c.msgs)
		t.Setenv("LANG", c.lang)
		if got := Detect(); got != c.want {
			t.Errorf("LC_ALL=%q LC_MESSAGES=%q LANG=%q: got %q, want %q", c.all, c.msgs, c.lang, got, c.want)
		}
	}
}

func TestMatch(t *testing.T) {
	for locale, want := range map[string]string{
		"pt-BR": "pt", "zh-Hans-CN": "zh", "de_DE.UTF-8": "de", "ja": "ja", "C": Fallback, "xx-YY": Fallback,
	} {
		if got := match(locale); got != want {
			t.Errorf("match(%q) = %q, want %q", locale, got, want)
		}
	}
}
