package service

import (
	"context"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

// DeviceService records the caller's installation (PUT /devices/current, B7a spec 5.2).
type DeviceService struct {
	store DeviceStore
	now   func() time.Time
}

func NewDeviceService(store DeviceStore, now func() time.Time) *DeviceService {
	return &DeviceService{store: store, now: now}
}

// uiLangs are the five UI languages; device locales outside them are stored as null.
var uiLangs = map[string]bool{"ja": true, "ko": true, "zh-Hant": true, "zh-Hans": true, "en": true}

// Register validates d and stores it. An empty token counts as no token.
func (s *DeviceService) Register(ctx context.Context, userID string, d model.DeviceRegistration) error {
	var bad []string
	if n := len(d.InstallID); n < 1 || n > 128 {
		bad = append(bad, "install_id")
	}
	if d.Platform != "ios" && d.Platform != "android" {
		bad = append(bad, "platform")
	}
	if d.PushToken != nil && len(*d.PushToken) > 4096 {
		bad = append(bad, "push_token")
	}
	if len(bad) > 0 {
		return &ValidationError{Fields: bad}
	}
	if d.PushToken != nil && *d.PushToken == "" {
		d.PushToken = nil
	}
	if d.Locale != nil && !uiLangs[*d.Locale] {
		d.Locale = nil
	}
	return s.store.Register(ctx, userID, d, s.now())
}
