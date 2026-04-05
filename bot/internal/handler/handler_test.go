package handler

import "testing"

func TestDetectLocale(t *testing.T) {
	tests := []struct {
		name     string
		langCode string
		want     string
	}{
		{"kazakh kk", "kk", "kk"},
		{"kazakh kz alias", "kz", "kk"},
		{"kazakh uppercase KK", "KK", "kk"},
		{"russian", "ru", "ru"},
		{"russian uppercase", "RU", "ru"},
		{"english explicit", "en", "en"},
		{"empty defaults to english", "", "en"},
		{"french defaults to english", "fr", "en"},
		{"german defaults to english", "de", "en"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := detectLocale(tt.langCode)
			if got != tt.want {
				t.Errorf("detectLocale(%q) = %q, want %q", tt.langCode, got, tt.want)
			}
		})
	}
}

func TestTextFunctionsReturnNonEmpty(t *testing.T) {
	locales := []string{"en", "kk", "ru"}

	tests := []struct {
		name string
		fn   func(string) string
	}{
		{"welcomeText", welcomeText},
		{"profileSchoolText", profileSchoolText},
		{"profileCityText", profileCityText},
		{"profileLanguageText", profileLanguageText},
		{"startTestText", startTestText},
	}

	for _, tt := range tests {
		for _, locale := range locales {
			t.Run(tt.name+"/"+locale, func(t *testing.T) {
				got := tt.fn(locale)
				if got == "" {
					t.Errorf("%s(%q) returned empty string", tt.name, locale)
				}
			})
		}
	}
}
