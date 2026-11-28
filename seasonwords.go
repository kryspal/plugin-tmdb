package main

// Season names generated when TMDB has no real one. The words are the ones the Android app uses for the same labels (season_number, season_specials), so a season reads the same in the app and in the library.
// Keys are the language (two letters); English and Chinese are handled in seasonName.

type seasonText struct{ season, specials string } // season has one %d for the number

var seasonWords = map[string]seasonText{
	"de": {"Staffel %d", "Specials"},
	"es": {"Temporada %d", "Especiales"},
	"fr": {"Saison %d", "Spéciaux"},
	"it": {"Stagione %d", "Speciali"},
	"ja": {"シーズン%d", "特別編"},
	"ko": {"시즌 %d", "스페셜"},
	"nl": {"Seizoen %d", "Specials"},
	"pl": {"Sezon %d", "Specjalne"},
	"pt": {"Temporada %d", "Especiais"},
	"ru": {"Сезон %d", "Спецвыпуски"},
	"th": {"ซีซั่น %d", "ตอนพิเศษ"},
	"tr": {"%d. Sezon", "Özel Bölümler"},
	"uk": {"Сезон %d", "Спецвипуски"},
	"vi": {"Mùa %d", "Tập đặc biệt"},
	"id": {"Musim %d", "Spesial"},
}

// certCountries is the certification country a library language falls back to when the language has no region (a library set to "de" reads German ratings, not American).
// pt means Brazil because the library language is pt-BR. The certification_country setting still wins.
var certCountries = map[string]string{
	"de": "DE", "fr": "FR", "es": "ES", "pt": "BR", "it": "IT", "ja": "JP", "ko": "KR", "nl": "NL", "pl": "PL", "tr": "TR", "ru": "RU", "uk": "UA", "vi": "VN", "th": "TH", "id": "ID",
}
