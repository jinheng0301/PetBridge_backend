package service

import (
	"strings"
	"time"
)

// Push kinds (B7a spec 6.1). They are also the FCM data "type".
const (
	PushMessage      = "message"
	PushMemberJoined = "member_joined"
	PushKicked       = "kicked"
	PushDissolved    = "dissolved"
	PushCodeVoid     = "code_void"
	PushCheckinNudge = "checkin_nudge"
	// B7b spec 7: a roommate asked to delete their account / restored it.
	PushMemberLeaving  = "member_leaving"
	PushMemberReturned = "member_returned"
	// Notice replies spec 5.2: someone replied to the user's room notice.
	PushReply = "notice_reply"

	// PushDailyLimit is how many notifications one user gets per local day.
	PushDailyLimit = 10
)

// InQuietHours reports whether now is in [23:00, 08:00) local time in tz.
// A missing or unknown zone means UTC, as for LocalDayBounds.
func InQuietHours(now time.Time, tz *string) bool {
	h := now.In(loadZone(tz)).Hour()
	return h >= 23 || h < 8
}

// PushLang picks the notification language: the device's locale, else the
// user's native language, else English.
func PushLang(deviceLocale, nativeLang *string) string {
	for _, l := range []*string{deviceLocale, nativeLang} {
		if l != nil && uiLangs[*l] {
			return *l
		}
	}
	return "en"
}

// pushCopy is spec 7.1; {name} is the actor's nickname. dissolved shares kicked's sentence.
var pushCopy = map[string]map[string]string{
	"zh-Hans": {
		PushMessage:        "{name} 给你寄来一封信 ✉️",
		PushMemberJoined:   "{name} 进了小屋 🏠",
		PushKicked:         "你已离开该小屋",
		PushCodeVoid:       "小屋已满，你的邀请码已失效",
		PushCheckinNudge:   "{name} 打卡了，一起来吧 ✨",
		PushMemberLeaving:  "{name} 申请注销账号，3 天后将离开小屋",
		PushMemberReturned: "{name} 回心转意，回到小屋啦 🏠",
		PushReply:          "{name} 回复了你的通知 💬",
	},
	"zh-Hant": {
		PushMessage:        "{name} 寄給你一封信 ✉️",
		PushMemberJoined:   "{name} 進了小屋 🏠",
		PushKicked:         "你已離開該小屋",
		PushCodeVoid:       "小屋已滿，你的邀請碼已失效",
		PushCheckinNudge:   "{name} 打卡了，一起來吧 ✨",
		PushMemberLeaving:  "{name} 申請註銷帳號，3 天後將離開小屋",
		PushMemberReturned: "{name} 回心轉意，回到小屋啦 🏠",
		PushReply:          "{name} 回覆了你的通知 💬",
	},
	"ja": {
		PushMessage:        "{name}さんから手紙が届いたよ ✉️",
		PushMemberJoined:   "{name}さんが小屋に来たよ 🏠",
		PushKicked:         "小屋から退出しました",
		PushCodeVoid:       "小屋が満員になり、招待コードは無効になりました",
		PushCheckinNudge:   "{name}さんがチェックインしたよ。一緒にしよう ✨",
		PushMemberLeaving:  "{name}さんがアカウント削除を申請しました。3日後に小屋を離れます",
		PushMemberReturned: "{name}さんが考え直して、小屋に戻ってきたよ 🏠",
		PushReply:          "{name}さんがあなたのお知らせに返信したよ 💬",
	},
	"ko": {
		PushMessage:        "{name}님이 편지를 보냈어요 ✉️",
		PushMemberJoined:   "{name}님이 오두막에 들어왔어요 🏠",
		PushKicked:         "오두막에서 나왔어요",
		PushCodeVoid:       "오두막이 가득 차서 초대 코드가 만료됐어요",
		PushCheckinNudge:   "{name}님이 출석했어요. 같이 해요 ✨",
		PushMemberLeaving:  "{name}님이 계정 삭제를 신청했어요. 3일 후 오두막을 떠나요",
		PushMemberReturned: "{name}님이 마음을 바꿔 오두막으로 돌아왔어요 🏠",
		PushReply:          "{name}님이 내 공지에 답글을 남겼어요 💬",
	},
	"en": {
		PushMessage:        "{name} sent you a letter ✉️",
		PushMemberJoined:   "{name} joined your cabin 🏠",
		PushKicked:         "You've left the cabin",
		PushCodeVoid:       "The cabin is full, so your invite code no longer works",
		PushCheckinNudge:   "{name} checked in. Come join them ✨",
		PushMemberLeaving:  "{name} asked to delete their account and will leave the cabin in 3 days",
		PushMemberReturned: "{name} changed their mind and is back in the cabin 🏠",
		PushReply:          "{name} replied to your notice 💬",
	},
}

// pushNoName stands in for a missing nickname.
var pushNoName = map[string]string{"zh-Hans": "搭子", "zh-Hant": "搭子", "ja": "なかま", "ko": "친구", "en": "A friend"}

// PushText is the notification body for kind in lang (one of the five UI
// languages). An unknown kind or language gives "".
func PushText(kind, lang, name string) string {
	if kind == PushDissolved {
		kind = PushKicked
	}
	if name == "" {
		name = pushNoName[lang]
	}
	return strings.ReplaceAll(pushCopy[lang][kind], "{name}", name)
}
