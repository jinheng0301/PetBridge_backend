// Package lang tells which of the app's five languages a message is written
// in, from the characters it uses (language detection spec, section 5). It
// is a pure function with no model call, so the send path can decide at once
// whether a receiver needs a translation; the translation prompt treats the
// result as a hint, so a wrong guess still translates correctly.
package lang

import (
	"strings"
	"unicode"
)

// The five language codes (BCP-47, as stored in users.native_lang).
const (
	EN     = "en"
	JA     = "ja"
	KO     = "ko"
	ZHHans = "zh-Hans"
	ZHHant = "zh-Hant"
)

var (
	simplifiedOnly  = runeSet(simplifiedOnlyChars)
	traditionalOnly = runeSet(traditionalOnlyChars)
)

func runeSet(s string) map[rune]struct{} {
	m := make(map[rune]struct{}, len(s)/3)
	for _, r := range s {
		m[r] = struct{}{}
	}
	return m
}

// Detect returns the language text is written in. senderNative breaks ties:
// a text with nothing to go on (emoji, digits), at most two Latin words, Han
// characters shared by both Chinese scripts, or kanji with no kana from a
// Japanese speaker. A senderNative outside the five counts as en.
func Detect(text, senderNative string) string {
	fallback := senderNative
	switch fallback {
	case EN, JA, KO, ZHHans, ZHHant:
	default:
		fallback = EN
	}

	var hangul, kana, han, latinWords, simp, trad int
	inWord := false
	for _, r := range text {
		isLatin := unicode.Is(unicode.Latin, r) && unicode.IsLetter(r)
		if isLatin && !inWord {
			latinWords++
		}
		inWord = isLatin
		switch {
		case unicode.Is(unicode.Hangul, r):
			hangul++
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			kana++
		case unicode.Is(unicode.Han, r):
			han++
			if _, ok := simplifiedOnly[r]; ok {
				simp++
			} else if _, ok := traditionalOnly[r]; ok {
				trad++
			}
		}
	}

	cjk := hangul + kana + han
	switch {
	case hangul > 0 && hangul*2 > cjk:
		return KO
	case kana > 0:
		return JA
	case latinWords > 0 && 2*latinWords > cjk:
		if cjk == 0 && latinWords <= 2 {
			return fallback
		}
		return EN
	case han > 0:
		if fallback == JA {
			return JA
		}
		switch {
		case simp > trad:
			return ZHHans
		case trad > simp:
			return ZHHant
		case strings.HasPrefix(fallback, "zh-"):
			return fallback
		default:
			return ZHHans
		}
	}
	return fallback
}
