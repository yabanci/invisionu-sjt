package distance

import "testing"

func TestClassifySchool(t *testing.T) {
	tests := []struct {
		name       string
		schoolName string
		want       string
	}{
		// Elite patterns
		{name: "NIS lowercase", schoolName: "nis almaty", want: "elite"},
		{name: "NIS uppercase", schoolName: "NIS Astana", want: "elite"},
		{name: "NIS mixed case", schoolName: "Nis Karaganda", want: "elite"},
		{name: "Nazarbayev school cyrillic", schoolName: "Назарбаев Интеллектуальная школа", want: "elite"},
		{name: "BIL with space", schoolName: "BIL Almaty", want: "elite"},
		{name: "BIL with dash", schoolName: "BIL-Astana", want: "elite"},
		{name: "daryn", schoolName: "Daryn School", want: "elite"},
		{name: "daryn cyrillic", schoolName: "Дарын лицей", want: "elite"},
		{name: "international school", schoolName: "Almaty International School", want: "elite"},
		{name: "international college", schoolName: "International College of Astana", want: "elite"},
		{name: "лицей with number", schoolName: "Лицей №15", want: "elite"},
		{name: "мектеп-лицей", schoolName: "Мектеп-лицей №7", want: "elite"},
		{name: "haileybury", schoolName: "Haileybury Almaty", want: "elite"},
		{name: "miras", schoolName: "Miras International School", want: "elite"},
		{name: "physmath", schoolName: "Physmath School", want: "elite"},
		{name: "физмат", schoolName: "Физмат лицей", want: "elite"},
		{name: "specialized school", schoolName: "Specialized School for Gifted", want: "elite"},
		{name: "специализированная школа", schoolName: "Специализированная школа №1", want: "elite"},

		// Rural patterns
		{name: "rural keyword", schoolName: "Rural School #5", want: "rural"},
		{name: "сельская школа", schoolName: "Сельская школа №3", want: "rural"},
		{name: "ауыл мектебі", schoolName: "Ауыл мектебі", want: "rural"},
		{name: "малокомп��ектная", schoolName: "Малокомплектная школа", want: "rural"},
		{name: "ungraded", schoolName: "Ungraded school", want: "rural"},

		// Standard (default)
		{name: "standard school", schoolName: "СОШ №45", want: "standard"},
		{name: "regular school", schoolName: "Школа №1", want: "standard"},
		{name: "gymnasium cyrillic", schoolName: "Гимназия №5", want: "standard"},
		{name: "empty name", schoolName: "", want: "standard"},
		{name: "random text", schoolName: "My School", want: "standard"},
		{name: "only spaces", schoolName: "   ", want: "standard"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifySchool(tt.schoolName)
			if got != tt.want {
				t.Errorf("classifySchool(%q) = %q, want %q", tt.schoolName, got, tt.want)
			}
		})
	}
}

func TestClassifyRegion(t *testing.T) {
	tests := []struct {
		name string
		city string
		want string
	}{
		// Metro
		{name: "Almaty english", city: "Almaty", want: "metro"},
		{name: "Almaty cyrillic", city: "Алматы", want: "metro"},
		{name: "Astana english", city: "Astana", want: "metro"},
		{name: "Astana cyrillic", city: "Астана", want: "metro"},
		{name: "Nur-Sultan english", city: "Nur-Sultan", want: "metro"},
		{name: "Nur-Sultan cyrillic", city: "Нур-Султан", want: "metro"},
		{name: "almaty lowercase", city: "almaty", want: "metro"},
		{name: "ALMATY uppercase", city: "ALMATY", want: "metro"},

		// City (regional centres)
		{name: "Shymkent english", city: "Shymkent", want: "city"},
		{name: "Shymkent cyrillic", city: "Шымкент", want: "city"},
		{name: "Karaganda english", city: "Karaganda", want: "city"},
		{name: "Karaganda cyrillic", city: "Қарағанды", want: "city"},
		{name: "Aktobe english", city: "Aktobe", want: "city"},
		{name: "Aktobe cyrillic", city: "Ақтөбе", want: "city"},
		{name: "Atyrau english", city: "Atyrau", want: "city"},
		{name: "Pavlodar english", city: "Pavlodar", want: "city"},
		{name: "Semey english", city: "Semey", want: "city"},
		{name: "Semey cyrillic", city: "Семей", want: "city"},
		{name: "Taraz english", city: "Taraz", want: "city"},
		{name: "Oral english", city: "Oral", want: "city"},
		{name: "Kostanay english", city: "Kostanay", want: "city"},
		{name: "Aktau english", city: "Aktau", want: "city"},
		{name: "Turkestan english", city: "Turkestan", want: "city"},
		{name: "Kyzylorda english", city: "Kyzylorda", want: "city"},
		{name: "Ust-Kamenogorsk", city: "Ust-Kamenogorsk", want: "city"},
		{name: "Oskemen english", city: "Oskemen", want: "city"},
		{name: "Oskemen cyrillic", city: "Өскемен", want: "city"},

		// Town (default — not in map)
		{name: "unknown village", city: "Аул Карой", want: "town"},
		{name: "empty city", city: "", want: "town"},
		{name: "random town", city: "Балхаш", want: "town"},
		{name: "only spaces", city: "   ", want: "town"},
		{name: "foreign city", city: "London", want: "town"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyRegion(tt.city)
			if got != tt.want {
				t.Errorf("classifyRegion(%q) = %q, want %q", tt.city, got, tt.want)
			}
		})
	}
}

func TestClassifySchoolExtraSpaces(t *testing.T) {
	tests := []struct {
		name       string
		schoolName string
		want       string
	}{
		{name: "leading spaces", schoolName: "   NIS Almaty", want: "elite"},
		{name: "trailing spaces", schoolName: "NIS Almaty   ", want: "elite"},
		{name: "both spaces", schoolName: "  Сельская школа  ", want: "rural"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifySchool(tt.schoolName)
			if got != tt.want {
				t.Errorf("classifySchool(%q) = %q, want %q", tt.schoolName, got, tt.want)
			}
		})
	}
}

func TestClassifyRegionExtraSpaces(t *testing.T) {
	tests := []struct {
		name string
		city string
		want string
	}{
		{name: "leading spaces", city: "  almaty", want: "metro"},
		{name: "trailing spaces", city: "almaty  ", want: "metro"},
		{name: "both spaces", city: "  shymkent  ", want: "city"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyRegion(tt.city)
			if got != tt.want {
				t.Errorf("classifyRegion(%q) = %q, want %q", tt.city, got, tt.want)
			}
		})
	}
}

func TestSchoolTypeFriction(t *testing.T) {
	tests := []struct {
		name  string
		stype string
		want  float64
	}{
		{name: "elite", stype: "elite", want: 0.0},
		{name: "standard", stype: "standard", want: 0.5},
		{name: "rural", stype: "rural", want: 1.0},
		{name: "unknown", stype: "unknown", want: 0.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := schoolTypeFriction(tt.stype)
			if got != tt.want {
				t.Errorf("schoolTypeFriction(%q) = %f, want %f", tt.stype, got, tt.want)
			}
		})
	}
}

func TestRegionTypeFriction(t *testing.T) {
	tests := []struct {
		name   string
		region string
		want   float64
	}{
		{name: "metro", region: "metro", want: 0.0},
		{name: "city", region: "city", want: 0.3},
		{name: "town", region: "town", want: 0.7},
		{name: "rural", region: "rural", want: 1.0},
		{name: "unknown", region: "other", want: 0.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := regionTypeFriction(tt.region)
			if got != tt.want {
				t.Errorf("regionTypeFriction(%q) = %f, want %f", tt.region, got, tt.want)
			}
		})
	}
}

func TestExtraInfraFriction(t *testing.T) {
	tests := []struct {
		name   string
		region string
		want   float64
	}{
		{name: "metro", region: "metro", want: 0.0},
		{name: "city", region: "city", want: 0.2},
		{name: "town", region: "town", want: 0.7},
		{name: "rural", region: "rural", want: 1.0},
		{name: "unknown", region: "xyz", want: 0.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extraInfraFriction(tt.region)
			if got != tt.want {
				t.Errorf("extraInfraFriction(%q) = %f, want %f", tt.region, got, tt.want)
			}
		})
	}
}

func TestBuildExplanation(t *testing.T) {
	tests := []struct {
		name        string
		school      string
		region      string
		score       float64
		wantContain string
	}{
		{name: "rural school high friction", school: "rural", region: "rural", score: 0.8, wantContain: "high educational friction"},
		{name: "elite metro low friction", school: "elite", region: "metro", score: 0.1, wantContain: "low educational friction"},
		{name: "standard moderate", school: "standard", region: "town", score: 0.4, wantContain: "moderate educational friction"},
		{name: "standard default", school: "standard", region: "city", score: 0.2, wantContain: "low educational friction"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildExplanation(tt.school, tt.region, tt.score)
			if got == "" {
				t.Error("buildExplanation returned empty string")
			}
			found := false
			if len(tt.wantContain) > 0 {
				for i := 0; i <= len(got)-len(tt.wantContain); i++ {
					if got[i:i+len(tt.wantContain)] == tt.wantContain {
						found = true
						break
					}
				}
			}
			if !found {
				t.Errorf("buildExplanation(%q, %q, %.1f) = %q, want to contain %q",
					tt.school, tt.region, tt.score, got, tt.wantContain)
			}
		})
	}
}
