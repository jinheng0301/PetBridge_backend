package model

import "time"

// ExportSchemaVersion is the schema_version of GET /me/export (B8a spec 5.1).
const ExportSchemaVersion = 1

// Export is the file GET /me/export returns. ExportService writes it field by
// field in this order; the struct is its shape for readers and tests.
type Export struct {
	SchemaVersion    int                    `json:"schema_version"`
	GeneratedAt      time.Time              `json:"generated_at"`
	Notes            map[string]string      `json:"notes"`
	Account          ExportAccount          `json:"account"`
	Rooms            []ExportRoom           `json:"rooms"`
	PastMemberships  []ExportPastMembership `json:"past_memberships"`
	InviteCodes      []ExportCode           `json:"invite_codes"`
	Checkins         []ExportCheckin        `json:"checkins"`
	Blocks           []ExportBlock          `json:"blocks"`
	Reports          []ExportReport         `json:"reports"`
	Devices          []ExportDevice         `json:"devices"`
	MessagesSent     []ExportSent           `json:"messages_sent"`
	MessagesReceived []ExportReceived       `json:"messages_received"`
}

type ExportAccount struct {
	UserID         string     `json:"user_id"`
	Nickname       *string    `json:"nickname"`
	NativeLang     *string    `json:"native_lang"`
	MBTI           *string    `json:"mbti"`
	PetType        *string    `json:"pet_type"`
	AgeBand        *string    `json:"age_band"`
	TZ             *string    `json:"tz"`
	Region         *string    `json:"region"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	OnboardedAt    *time.Time `json:"onboarded_at"`
	DeleteAfter    *time.Time `json:"delete_after"`
	LoginProviders []string   `json:"login_providers"`
}

// ExportRoom is a room the user sits in now. Members carry only what a name
// tag shows in the app.
type ExportRoom struct {
	RoomID   string         `json:"room_id"`
	IsOwner  bool           `json:"is_owner"`
	JoinedAt time.Time      `json:"joined_at"`
	Energy   int            `json:"energy"`
	Decor    []string       `json:"decor"`
	Members  []ExportMember `json:"members"`
}

type ExportMember struct {
	Nickname *string `json:"nickname"`
	PetType  *string `json:"pet_type"`
	Role     string  `json:"role"`
}

// ExportPastMembership is a seat the user has left; no members are listed.
type ExportPastMembership struct {
	RoomID     string    `json:"room_id"`
	JoinedAt   time.Time `json:"joined_at"`
	LeftAt     time.Time `json:"left_at"`
	LeftReason string    `json:"left_reason"`
}

// ExportCode is a code issued to the user; who used it is not exported.
type ExportCode struct {
	Code      string    `json:"code"`
	Source    string    `json:"source"`
	Status    string    `json:"status"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Used      bool      `json:"used"`
}

type ExportCheckin struct {
	RoomID    string    `json:"room_id"`
	LocalDay  string    `json:"local_day"` // YYYY-MM-DD in the user's time zone
	Energy    int       `json:"energy"`
	CreatedAt time.Time `json:"created_at"`
}

type ExportBlock struct {
	Nickname  *string   `json:"nickname"`
	CreatedAt time.Time `json:"created_at"`
}

// ExportReport is a report the user filed; the operator's notes are not exported.
type ExportReport struct {
	CreatedAt time.Time `json:"created_at"`
	Reason    string    `json:"reason"`
	Note      *string   `json:"note"`
	Status    string    `json:"status"`
}

// ExportDevice never carries the push token.
type ExportDevice struct {
	Platform        string     `json:"platform"`
	Locale          *string    `json:"locale"`
	WidgetInstalled bool       `json:"widget_installed"`
	LastSeenAt      *time.Time `json:"last_seen_at"`
}

// ExportSent is a message the user sent. Removed marks one taken down by
// moderation (its sender still sees it in the app).
type ExportSent struct {
	ID              string    `json:"id"`
	CreatedAt       time.Time `json:"created_at"`
	RoomID          string    `json:"room_id"`
	Scope           string    `json:"scope"`
	ToNickname      *string   `json:"to_nickname"` // dm only
	Kind            string    `json:"kind"`
	PhraseID        *string   `json:"phrase_id"`
	SrcLang         string    `json:"src_lang"`
	Body            string    `json:"body"`
	PolishRequested bool      `json:"polish_requested"`
	Removed         bool      `json:"removed"`
}

// ExportReceived is a message delivered to the user as the app shows it.
type ExportReceived struct {
	ID             string    `json:"id"`
	CreatedAt      time.Time `json:"created_at"`
	RoomID         string    `json:"room_id"`
	Scope          string    `json:"scope"`
	SenderNickname *string   `json:"sender_nickname"`
	SenderDeleted  bool      `json:"sender_deleted"`
	Kind           string    `json:"kind"`
	PhraseID       *string   `json:"phrase_id"`
	SrcLang        string    `json:"src_lang"`
	Body           string    `json:"body"`
	TargetLang     string    `json:"target_lang"`
	Translation    *string   `json:"translation"`
	Polished       *string   `json:"polished"`
}
