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

