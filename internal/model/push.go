package model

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

