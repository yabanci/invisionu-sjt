package distance

// KazakhstanCities maps city/town names (lowercase, trimmed) to region type.
// metro = Almaty, Astana (highest resources)
// city  = regional centres
// town  = any other settlement with a population centre
// rural = villages, auls, unrecognised settlements
var KazakhstanCities = map[string]string{
	"almaty":          "metro",
	"алматы":          "metro",
	"astana":          "metro",
	"астана":          "metro",
	"nur-sultan":      "metro",
	"нур-султан":      "metro",
	"shymkent":        "city",
	"шымкент":         "city",
	"karaganda":       "city",
	"қарағанды":       "city",
	"karagandy":       "city",
	"aktobe":          "city",
	"ақтөбе":          "city",
	"atyrau":          "city",
	"атырау":          "city",
	"pavlodar":        "city",
	"павлодар":        "city",
	"ust-kamenogorsk": "city",
	"өскемен":         "city",
	"oskemen":         "city",
	"semey":           "city",
	"семей":           "city",
	"taraz":           "city",
	"тараз":           "city",
	"kokshetau":       "city",
	"көкшетау":        "city",
	"petropavlovsk":   "city",
	"петропавловск":   "city",
	"oral":            "city",
	"орал":            "city",
	"kostanay":        "city",
	"қостанай":        "city",
	"aktau":           "city",
	"ақтау":           "city",
	"turkestan":       "city",
	"түркістан":       "city",
	"taldykorgan":     "city",
	"талдықорған":     "city",
	"kyzylorda":       "city",
	"қызылорда":       "city",
}

// EliteSchoolPatterns — substrings that identify high-resource schools.
// Match against lowercase school name.
var EliteSchoolPatterns = []string{
	"nis", "назарбаев интеллектуальн",
	"bil ", "bil-", "бил ",
	"daryn", "дарын",
	"international school", "international college",
	"мектеп-лицей", "лицей №", "лицей no",
	"haileybury", "miras", "aga khan",
	"physmath", "физмат",
	"специализированная школа", "specialized school",
}
