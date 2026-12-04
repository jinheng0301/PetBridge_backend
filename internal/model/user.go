package model

import "time"

type OnboardingInput struct {
	NativeLang string `json:"native_lang"`
	MBTI       string `json:"mbti"`
	Nickname   string `json:"nickname"`
	AgeBand    string `json:"age_band"`
	TZ         string `json:"tz"`
}

type Profile struct {
	ID         string  `json:"id"`
	Nickname   *string `json:"nickname"`
	NativeLang *string `json:"native_lang"`
	MBTI       *string `json:"mbti"`
	PetType    *string `json:"pet_type"`
	AgeBand    *string `json:"age_band"`
	TZ         *string `json:"tz"`
	Onboarded  bool    `json:"onboarded"`
	// AccountState is "active" or "pending_deletion" (B7b); DeleteAfter is set while pending.
	AccountState string     `json:"account_state"`
	DeleteAfter  *time.Time `json:"delete_after"`
	// NativeLangNextChangeAt is when native_lang may change again; nil when
	// it may change now (language detection spec 6.3). Set by UserService.
	NativeLangNextChangeAt *time.Time `json:"native_lang_next_change_at"`
	// NativeLangChangedAt is users.native_lang_changed_at (nil: never changed).
	NativeLangChangedAt *time.Time `json:"-"`
}

// AccountState is users.status with the deletion deadline (B7b spec 4).
type AccountState struct {
	Status      string
	DeleteAfter *time.Time
}

type PetInfo struct {
	Type string `json:"type"`
	MBTI string `json:"mbti"`
}

type RoomInfo struct {
	ID          string `json:"id"`
	MemberCount int    `json:"member_count"`
	Capacity    int    `json:"capacity"`
}

type CodeInfo struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

type OnboardingResult struct {
	User       Profile  `json:"user"`
	Pet        PetInfo  `json:"pet"`
	Room       RoomInfo `json:"room"`
	InviteCode CodeInfo `json:"invite_code"`
}
