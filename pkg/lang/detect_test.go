package lang_test

import (
	"testing"

	"github.com/jinheng0301/petbridge/pkg/lang"
)

func TestDetect(t *testing.T) {
	cases := []struct{ text, sender, want string }{
		{"hwere are you going now? return my bag now!", "zh-Hant", "en"},
		{"baby how are uyou today?", "zh-Hant", "en"},
		{"ok", "zh-Hans", "zh-Hans"}, // at most two Latin words: the sender's language
		{"lol www", "ja", "ja"},
		{"see you soon", "zh-Hans", "en"}, // three words
		{"你现在去哪了？快把包还给我！", "zh-Hant", "zh-Hans"},
		{"你現在去哪了？快把包還給我！", "zh-Hans", "zh-Hant"},
		{"你好", "zh-Hant", "zh-Hant"}, // shared characters: the sender's Chinese
		{"你好", "en", "zh-Hans"},      // shared characters, sender not Chinese
		{"東京大学", "ja", "ja"},         // kanji only, sender ja
		{"ありがとう", "en", "ja"},
		{"明日は雨", "ko", "ja"},
		{"고마워요", "en", "ko"},
		{"明天 meeting 改到 3 点", "en", "zh-Hans"},
		{"I met 王小明 today at the station", "zh-Hans", "en"},
		{"👍👍", "ko", "ko"},
		{"12:30", "ja", "ja"},
		{"", "en", "en"},
		{"ok", "fr", "en"}, // unknown sender language falls back to en
		// Characters standard in both scripts must not decide (final review).
		{"去台北吧", "zh-Hant", "zh-Hant"},
		{"台北下雨", "zh-Hant", "zh-Hant"},
		{"不准哭", "zh-Hant", "zh-Hant"},
		{"我只有一碗面", "zh-Hant", "zh-Hant"},
		{"著名作家", "zh-Hans", "zh-Hans"},
		{"一览无余", "zh-Hans", "zh-Hans"},
	}
	for _, c := range cases {
		if got := lang.Detect(c.text, c.sender); got != c.want {
			t.Errorf("Detect(%q, %q) = %q, want %q", c.text, c.sender, got, c.want)
		}
	}
}

func TestDetectStable(t *testing.T) {
	for _, s := range []string{"你现在去哪了", "see you at the station", "明日は雨"} {
		if a, b := lang.Detect(s, "en"), lang.Detect(s, "en"); a != b {
			t.Errorf("Detect(%q) not stable: %q then %q", s, a, b)
		}
	}
}

func TestConstants(t *testing.T) {
	if lang.EN != "en" || lang.JA != "ja" || lang.KO != "ko" || lang.ZHHans != "zh-Hans" || lang.ZHHant != "zh-Hant" {
		t.Fatal("language codes changed")
	}
}
