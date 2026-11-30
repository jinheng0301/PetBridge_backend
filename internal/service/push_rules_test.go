package service

import (
	"strings"
	"testing"
	"time"
)

func TestQuietHours(t *testing.T) {
	tz := "Asia/Tokyo"
	jst, _ := time.LoadLocation(tz)
	cases := []struct {
		h, m, s int
		want    bool
	}{{22, 59, 59, false}, {23, 0, 0, true}, {3, 0, 0, true}, {7, 59, 59, true}, {8, 0, 0, false}}
	for _, c := range cases {
		now := time.Date(2026, 11, 29, c.h, c.m, c.s, 0, jst).UTC()
		if got := InQuietHours(now, &tz); got != c.want {
			t.Errorf("%02d:%02d:%02d: got %v want %v", c.h, c.m, c.s, got, c.want)
		}
	}
}

func TestQuietHours_BadZoneIsUTC(t *testing.T) {
	empty, bad := "", "Nope/Zone"
	for name, tz := range map[string]*string{"nil": nil, "empty": &empty, "bad": &bad} {
		if !InQuietHours(time.Date(2026, 11, 29, 23, 30, 0, 0, time.UTC), tz) {
			t.Errorf("%s: 23:30 UTC should be quiet", name)
		}
		if InQuietHours(time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC), tz) {
			t.Errorf("%s: 12:00 UTC should not be quiet", name)
		}
	}
}

func TestPushLang(t *testing.T) {
	cases := []struct {
		dev, native *string
		want        string
	}{
		{strp("ja"), strp("ko"), "ja"},
		{strp("fr"), strp("ko"), "ko"},
		{nil, nil, "en"},
		{nil, strp("zh-Hant"), "zh-Hant"},
		{strp("fr"), strp("de"), "en"},
	}
	for _, c := range cases {
		if got := PushLang(c.dev, c.native); got != c.want {
			t.Errorf("PushLang(%v, %v) = %q want %q", c.dev, c.native, got, c.want)
		}
	}
}

// pushCopyWant is spec 7.1 with {name} = "N".
var pushCopyWant = map[string]map[string]string{
	"zh-Hans": {PushMessage: "N 给你寄来一封信 ✉️", PushMemberJoined: "N 进了小屋 🏠", PushKicked: "你已离开该小屋",
		PushDissolved: "你已离开该小屋", PushCodeVoid: "小屋已满，你的邀请码已失效", PushCheckinNudge: "N 打卡了，一起来吧 ✨"},
	"zh-Hant": {PushMessage: "N 寄給你一封信 ✉️", PushMemberJoined: "N 進了小屋 🏠", PushKicked: "你已離開該小屋",
		PushDissolved: "你已離開該小屋", PushCodeVoid: "小屋已滿，你的邀請碼已失效", PushCheckinNudge: "N 打卡了，一起來吧 ✨"},
	"ja": {PushMessage: "Nさんから手紙が届いたよ ✉️", PushMemberJoined: "Nさんが小屋に来たよ 🏠", PushKicked: "小屋から退出しました",
		PushDissolved: "小屋から退出しました", PushCodeVoid: "小屋が満員になり、招待コードは無効になりました",
		PushCheckinNudge: "Nさんがチェックインしたよ。一緒にしよう ✨"},
	"ko": {PushMessage: "N님이 편지를 보냈어요 ✉️", PushMemberJoined: "N님이 오두막에 들어왔어요 🏠", PushKicked: "오두막에서 나왔어요",
		PushDissolved: "오두막에서 나왔어요", PushCodeVoid: "오두막이 가득 차서 초대 코드가 만료됐어요",
		PushCheckinNudge: "N님이 출석했어요. 같이 해요 ✨"},
	"en": {PushMessage: "N sent you a letter ✉️", PushMemberJoined: "N joined your cabin 🏠", PushKicked: "You've left the cabin",
		PushDissolved: "You've left the cabin", PushCodeVoid: "The cabin is full, so your invite code no longer works",
		PushCheckinNudge: "N checked in. Come join them ✨"},
}

func TestPushText(t *testing.T) {
	n := 0
	for lang, kinds := range pushCopyWant {
		for kind, want := range kinds {
			n++
			if got := PushText(kind, lang, "N"); got != want {
				t.Errorf("%s/%s: got %q want %q", lang, kind, got, want)
			}
		}
	}
	if n != 30 {
		t.Fatalf("table has %d entries", n)
	}
	placeholders := map[string]string{"zh-Hans": "搭子 给你寄来一封信 ✉️", "zh-Hant": "搭子 寄給你一封信 ✉️",
		"ja": "なかまさんから手紙が届いたよ ✉️", "ko": "친구님이 편지를 보냈어요 ✉️", "en": "A friend sent you a letter ✉️"}
	for lang, want := range placeholders {
		if got := PushText(PushMessage, lang, ""); got != want {
			t.Errorf("%s empty name: %q", lang, got)
		}
	}
	if got := PushText("bogus", "en", "N"); got != "" {
		t.Errorf("unknown kind: %q", got)
	}
}

func TestPushText_NoTemplateLeak(t *testing.T) {
	for lang := range pushCopyWant {
		for kind := range pushCopyWant[lang] {
			for _, name := range []string{"", "Mika"} {
				if s := PushText(kind, lang, name); s == "" || strings.Contains(s, "{name}") {
					t.Errorf("%s/%s/%q: %q", lang, kind, name, s)
				}
			}
		}
	}
}

func TestPushText_LeavingReturned(t *testing.T) {
	want := map[string][2]string{
		"zh-Hans": {"Mika 申请注销账号，3 天后将离开小屋", "Mika 回心转意，回到小屋啦 🏠"},
		"zh-Hant": {"Mika 申請註銷帳號，3 天後將離開小屋", "Mika 回心轉意，回到小屋啦 🏠"},
		"ja":      {"Mikaさんがアカウント削除を申請しました。3日後に小屋を離れます", "Mikaさんが考え直して、小屋に戻ってきたよ 🏠"},
		"ko":      {"Mika님이 계정 삭제를 신청했어요. 3일 후 오두막을 떠나요", "Mika님이 마음을 바꿔 오두막으로 돌아왔어요 🏠"},
		"en":      {"Mika asked to delete their account and will leave the cabin in 3 days", "Mika changed their mind and is back in the cabin 🏠"},
	}
	for lang, w := range want {
		if got := PushText(PushMemberLeaving, lang, "Mika"); got != w[0] {
			t.Errorf("%s leaving = %q", lang, got)
		}
		if got := PushText(PushMemberReturned, lang, "Mika"); got != w[1] {
			t.Errorf("%s returned = %q", lang, got)
		}
	}
}
