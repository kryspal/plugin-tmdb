package main

import (
	"regexp"
	"strconv"
	"strings"
)

// Choosing translated names. When the target language has no translation, TMDB returns the original-language title in title and name instead of an empty string, and the episode name is a placeholder such as
// "Episode N" (in Chinese or English); so do not check whether the field is empty, check whether translations has a translation for that language.

// tmdbTranslation is one entry of translations. Movies use title, the others use name; a person's biography is in biography.
type tmdbTranslation struct {
	Lang   string `json:"iso_639_1"`
	Region string `json:"iso_3166_1"`
	Data   struct {
		Title     string `json:"title"`
		Name      string `json:"name"`
		Overview  string `json:"overview"`
		Tagline   string `json:"tagline"`
		Biography string `json:"biography"`
	} `json:"data"`
}

type tmdbTranslations struct {
	Translations []tmdbTranslation `json:"translations"`
}

func (t tmdbTranslation) locale() locale { return locale{lang: t.Lang, region: t.Region} }

// title is a movie's title or another kind's name.
func (t tmdbTranslation) title() string { return first(t.Data.Title, t.Data.Name) }

// placeholderRE matches names with no content: "Episode 3", "Season 2", their Chinese equivalents (episode N, season N, in Arabic or Chinese numerals), and plain digits.
var placeholderRE = regexp.MustCompile(`(?i)^\s*(?:\x{7b2c}\s*[0-9\x{ff10}-\x{ff19}\x{4e00}\x{4e8c}\x{4e09}\x{56db}\x{4e94}\x{516d}\x{4e03}\x{516b}\x{4e5d}\x{5341}\x{767e}\x{5343}\x{96f6}\x{3007}\x{4e24}\x{5169}]+\s*[\x{96c6}\x{8a71}\x{8bdd}\x{5b63}\x{56de}\x{90e8}]|` +
	placeholderWords + `\s*\.?\s*[0-9\x{ff10}-\x{ff19}]+|[0-9\x{ff10}-\x{ff19}]+\s*\.?\s*` + placeholderSuffixWords + `|[0-9\x{ff10}-\x{ff19}]+)\s*$`)

// placeholderWords are the words for "episode" and "season" that TMDB's localized placeholders start with ("Episode 3", "Folge 3", "Temporada 2"), in the languages a library can use.
const placeholderWords = `(?:episode|ep|season|chapter|\x{e9}pisode|saison|folge|staffel|episodio|stagione|temporada|cap\x{ed}tulo|epis\x{f3}dio|aflevering|seizoen|odcinek|sezon|b\x{f6}l\x{fc}m|musim|t\x{1ead}p|m\x{f9}a|` +
	`\x{435}\x{43f}\x{456}\x{437}\x{43e}\x{434}|\x{44d}\x{43f}\x{438}\x{437}\x{43e}\x{434}|\x{441}\x{435}\x{440}\x{438}\x{44f}|\x{441}\x{435}\x{440}\x{456}\x{44f}|\x{441}\x{435}\x{437}\x{43e}\x{43d}|` +
	`\x{30a8}\x{30d4}\x{30bd}\x{30fc}\x{30c9}|\x{30b7}\x{30fc}\x{30ba}\x{30f3}|\x{c5d0}\x{d53c}\x{c18c}\x{b4dc}|\x{c2dc}\x{c98c}|\x{e15}\x{e2d}\x{e19}\x{e17}\x{e35}\x{e48}|\x{e0b}\x{e35}\x{e0b}\x{e31}\x{e48}\x{e19})`

// placeholderSuffixWords are the same words in languages that put the number first ("3. B\u00f6l\u00fcm", "2. Sezon", and the Korean number-first form).
const placeholderSuffixWords = `(?:b\x{f6}l\x{fc}m|sezon|\x{d654})`

// isPlaceholder reports whether a name is a placeholder (treated as a missing translation).
func isPlaceholder(s string) bool { return placeholderRE.MatchString(s) }

// picked is the chosen text and its source language (used to decide whether Simplified/Traditional conversion is needed).
type picked struct {
	text string
	from locale
}

// pick finds the first usable value in translations along the fallback chain: same language and region first; when a language on the chain has no region (for example ja), matching the language is enough.
// usable decides whether a value is usable (non-empty, not a placeholder).
func pick(ts []tmdbTranslation, ch []locale, field func(tmdbTranslation) string, usable func(string) bool) (picked, bool) {
	for _, want := range ch {
		for _, t := range ts {
			if t.Lang != want.lang || want.region != "" && t.Region != want.region {
				continue
			}
			if v := strings.TrimSpace(field(t)); usable(v) {
				return picked{text: v, from: t.locale()}, true
			}
		}
	}
	return picked{}, false
}

func nonEmpty(s string) bool { return s != "" }

func realName(s string) bool { return s != "" && !isPlaceholder(s) }

// localize converts the chosen text to the target language's Chinese script (when needed).
func (p *provider) localize(v picked, target locale) string {
	return p.conv.convert(v.text, v.from, target)
}

// seasonName is the name generated from the target language when a season has no real translation. Season 0 is "Specials".
func seasonName(target locale, n int) string {
	if t, ok := seasonWords[target.lang]; ok {
		if n == 0 {
			return t.specials
		}
		return strings.Replace(t.season, "%d", strconv.Itoa(n), 1)
	}
	switch {
	case target.lang == "zh" && n == 0 && target.script() == "Hant":
		return "特別篇"
	case target.lang == "zh" && n == 0:
		return "特别篇"
	case target.lang == "zh":
		return "第 " + strconv.Itoa(n) + " 季"
	case n == 0:
		return "Specials"
	}
	return "Season " + strconv.Itoa(n)
}

// collectionSuffixRE matches the common Chinese series suffix on collection names: "(series)" in full-width or half-width parentheses, or a trailing Collection (which must be preceded by whitespace).
var collectionSuffixRE = regexp.MustCompile(`(?i)(\s*[（(]\s*系列\s*[）)]|\s+Collection)\s*$`)

// collectionName returns the collection name; with trim_collection_suffix set the suffix is removed. When nothing is left, the original name is kept.
func (p *provider) collectionName(name string) string {
	if !p.trimSeries.Load() {
		return name
	}
	if t := collectionSuffixRE.ReplaceAllString(name, ""); strings.TrimSpace(t) != "" {
		return strings.TrimSpace(t)
	}
	return name
}
