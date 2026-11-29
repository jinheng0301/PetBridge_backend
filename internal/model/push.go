package model

import "time"

// DeviceRegistration is what a client reports about one installation
// (PUT /devices/current). A nil PushToken means the device takes no pushes.
type DeviceRegistration struct {
	InstallID       string  `json:"install_id"`
	Platform        string  `json:"platform"`
	PushToken       *string `json:"push_token"`
	Locale          *string `json:"locale"`
	WidgetInstalled bool    `json:"widget_installed"`
}

// Device is a registered installation that can receive a push or a Widget refresh.
type Device struct {
	ID              string
	PushToken       string
	Locale          *string
	WidgetInstalled bool
}

// PushJob is one notification for one user (asynq push:send, B7a spec 6.2).
// It carries no message text.
type PushJob struct {
	Kind          string    `json:"kind"`
	UserID        string    `json:"user_id"`
	RoomID        string    `json:"room_id"`
	ActorID       string    `json:"actor_id"`
	ActorNickname string    `json:"actor_nickname"`
	PeerID        *string   `json:"peer_id,omitempty"`
	EventAt       time.Time `json:"event_at"`
}

// WidgetJob asks one user's Widget devices to refresh (asynq push:widget).
type WidgetJob struct {
	UserID string `json:"user_id"`
	RoomID string `json:"room_id"`
}

// LatestLetter is the newest letter a viewer received in a room, without its text (B7a spec 8.2).
type LatestLetter struct {
	FromNickname *string   `json:"from_nickname"`
	Scope        string    `json:"scope"`
	SentAt       time.Time `json:"sent_at"`
}

// WidgetMember is another seated member as the Widget shows them.
type WidgetMember struct {
	UserID   string  `json:"user_id"`
	Nickname *string `json:"nickname"`
	PetType  *string `json:"pet_type"`
	Presence string  `json:"presence"`
}

// WidgetRoom is one room the viewer sits in.
type WidgetRoom struct {
	RoomID       string         `json:"room_id"`
	IsOwn        bool           `json:"is_own"`
	Members      []WidgetMember `json:"members"` // never nil; excludes the viewer
	LatestLetter *LatestLetter  `json:"latest_letter"`
}

// WidgetMe is the viewer's own part of the snapshot.
type WidgetMe struct {
	PetType *string `json:"pet_type"`
}

// WidgetSnapshot is GET /widget/snapshot (spec 8.2).
type WidgetSnapshot struct {
	GeneratedAt time.Time    `json:"generated_at"`
	Me          WidgetMe     `json:"me"`
	Rooms       []WidgetRoom `json:"rooms"` // never nil; own room first
}

// ShareCard is what a poster needs for one code, with no personal data (spec 10).
type ShareCard struct {
	Code        string    `json:"code"`
	Status      string    `json:"status"` // unused | used | expired | void
	ExpiresAt   time.Time `json:"expires_at"`
	PetType     *string   `json:"pet_type"`
	MemberCount int       `json:"member_count"`
	Capacity    int       `json:"capacity"`
	MemberPets  []string  `json:"member_pets"` // never nil
}
