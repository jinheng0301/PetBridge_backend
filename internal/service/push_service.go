package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/pkg/fcm"
)

// ErrPushAuth means FCM refused our credentials: retrying cannot help.
var ErrPushAuth = errors.New("push: credentials rejected")

// PushSender delivers one FCM message (fcm.Sender).
type PushSender interface {
	Send(ctx context.Context, m fcm.Message) (fcm.Outcome, error)
}

// PresenceCounter counts a user's live WebSocket connections.
type PresenceCounter interface {
	Count(ctx context.Context, userID string, now time.Time) (int, error)
}

const (
	pushTitle   = "PetBridge"
	pushChannel = "messages"
)

// PushService runs one push or widget-refresh job in the worker (B7a spec 6.3, 6.4, 8.1).
type PushService struct {
	users    UserStore
	members  RoomMemberStore
	checkins CheckinStore
	presence PresenceCounter
	gate     PushGate
	devices  DeviceStore
	sender   PushSender
	onResult func(kind, result string)
	now      func() time.Time
	log      *slog.Logger
}

func NewPushService(users UserStore, members RoomMemberStore, checkins CheckinStore, presence PresenceCounter,
	gate PushGate, devices DeviceStore, sender PushSender, onResult func(kind, result string),
	now func() time.Time, log *slog.Logger) *PushService {
	if onResult == nil {
		onResult = func(string, string) {}
	}
	return &PushService{users: users, members: members, checkins: checkins, presence: presence, gate: gate,
		devices: devices, sender: sender, onResult: onResult, now: now, log: log}
}

// Send applies spec 6.3's checks in order and sends to every device of the
// user. A dropped job returns nil. taskID is the asynq task id: once a run of
// that task has passed the merge, once-a-day and daily-count steps, its
// retries skip them, since the first pass already counted it. A run that
// failed before those steps takes them on the retry. "" always takes them.
func (s *PushService) Send(ctx context.Context, j model.PushJob, taskID string) error {
	prof, status, err := s.users.LoadProfile(ctx, j.UserID, false)
	if errors.Is(err, model.ErrNotFound) {
		return s.drop(j.Kind, "inactive")
	}
	if err != nil {
		return err
	}
	if status != "active" {
		return s.drop(j.Kind, "inactive")
	}
	now := s.now()
	if s.online(ctx, j.UserID, now) {
		return s.drop(j.Kind, "online")
	}
	if InQuietHours(now, prof.TZ) {
		return s.drop(j.Kind, "quiet")
	}
	day, _ := LocalDay(now, prof.TZ)
	if j.Kind == PushCheckinNudge {
		pending, err := s.stillPending(ctx, j, day)
		if err != nil {
			return err
		}
		if !pending {
			return s.drop(j.Kind, "stale")
		}
	}
	if !s.alreadyGated(ctx, taskID) {
		if reason := s.gates(ctx, j, day); reason != "" {
			return s.drop(j.Kind, reason)
		}
		if taskID != "" {
			s.gateErr(s.gate.MarkGated(ctx, taskID))
		}
	}
	devices, err := s.devices.ForPush(ctx, j.UserID)
	if err != nil {
		return err
	}
	if len(devices) == 0 {
		return s.drop(j.Kind, "no_device")
	}
	data := map[string]string{"type": j.Kind, "room_id": j.RoomID}
	if j.PeerID != nil {
		data["peer_id"] = *j.PeerID
	}
	tag := j.RoomID
	if j.Kind == PushKicked || j.Kind == PushDissolved || j.Kind == PushCodeVoid {
		tag = ""
	}
	return s.deliver(ctx, j.Kind, devices, func(d model.Device) fcm.Message {
		return fcm.Message{Token: d.PushToken, Title: pushTitle, Data: data, ChannelID: pushChannel, Tag: tag,
			Body: PushText(j.Kind, PushLang(d.Locale, prof.NativeLang), j.ActorNickname), HighPriority: true}
	})
}

// Widget sends a data-only refresh to the user's Widget devices. Quiet hours
// and the daily limit do not apply (spec 8.1).
func (s *PushService) Widget(ctx context.Context, j model.WidgetJob) error {
	const kind = "widget"
	_, status, err := s.users.LoadProfile(ctx, j.UserID, false)
	if errors.Is(err, model.ErrNotFound) || (err == nil && status != "active") {
		return s.drop(kind, "inactive")
	}
	if err != nil {
		return err
	}
	if s.online(ctx, j.UserID, s.now()) {
		return s.drop(kind, "online")
	}
	devices, err := s.devices.ForWidget(ctx, j.UserID)
	if err != nil {
		return err
	}
	if len(devices) == 0 {
		return s.drop(kind, "no_device")
	}
	data := map[string]string{"type": "widget.refresh"}
	return s.deliver(ctx, kind, devices, func(d model.Device) fcm.Message {
		return fcm.Message{Token: d.PushToken, Data: data}
	})
}

// online is true when the user has a live connection. A presence error
// counts as offline: one extra notification beats a missed one.
func (s *PushService) online(ctx context.Context, userID string, now time.Time) bool {
	n, err := s.presence.Count(ctx, userID, now)
	if err != nil {
		s.log.Warn("push: presence unavailable, treating as offline", "err", err.Error())
		return false
	}
	return n > 0
}

// stillPending: the receiver is still seated and has not checked in to the room today.
func (s *PushService) stillPending(ctx context.Context, j model.PushJob, day string) (bool, error) {
	seated, err := s.members.IsActiveMember(ctx, j.RoomID, j.UserID)
	if err != nil || !seated {
		return false, err
	}
	mcs, err := s.checkins.MemberCheckins(ctx, j.RoomID)
	if err != nil {
		return false, err
	}
	for _, mc := range mcs {
		if mc.UserID == j.UserID {
			return mc.LastDay == nil || *mc.LastDay != day, nil
		}
	}
	return true, nil
}

// alreadyGated: an earlier run of this task passed the gates. A Redis error
// runs them again (at worst one extra count).
func (s *PushService) alreadyGated(ctx context.Context, taskID string) bool {
	if taskID == "" {
		return false
	}
	g, err := s.gate.Gated(ctx, taskID)
	s.gateErr(err)
	return err == nil && g
}

// gates runs the Redis steps 5–7 and returns the drop reason, or "".
// A Redis error lets the notification through.
func (s *PushService) gates(ctx context.Context, j model.PushJob, day string) string {
	switch j.Kind {
	case PushMemberLeaving, PushMemberReturned:
		return "" // rare and important: no merging, not counted (B7b spec 7)
	case PushMessage, PushMemberJoined, PushReply:
		first, err := s.gate.Merge(ctx, j.UserID, j.RoomID)
		if err == nil && !first {
			return "merged"
		}
		s.gateErr(err)
	case PushCheckinNudge:
		first, err := s.gate.NudgeOnce(ctx, j.UserID, j.RoomID, day)
		if err == nil && !first {
			return "nudged"
		}
		s.gateErr(err)
	}
	n, err := s.gate.CountDaily(ctx, j.UserID, day)
	if err == nil && n > PushDailyLimit {
		return "daily_cap"
	}
	s.gateErr(err)
	return ""
}

func (s *PushService) gateErr(err error) {
	if err != nil {
		s.log.Warn("push: rule store unavailable, sending anyway", "err", err.Error())
	}
}

// deliver sends one message per device and maps the outcomes (spec 6.4):
// any Sent succeeds; otherwise refused credentials stop retries, a retryable
// failure asks asynq to retry, and anything else is given up.
func (s *PushService) deliver(ctx context.Context, kind string, devices []model.Device, msg func(model.Device) fcm.Message) error {
	var sent, retry, auth bool
	for _, d := range devices {
		out, err := s.sender.Send(ctx, msg(d))
		switch out {
		case fcm.Sent:
			sent = true
		case fcm.BadToken:
			if derr := s.devices.DropToken(ctx, d.PushToken); derr != nil {
				s.log.Warn("push: dropping a dead token failed", "device_id", d.ID, "err", derr.Error())
			}
		case fcm.Retryable:
			retry = true
		case fcm.AuthFailed:
			auth = true
			s.log.Error("push: fcm refused our credentials", "kind", kind, "err", errString(err))
		default:
			s.log.Warn("push: fcm rejected the message", "kind", kind, "device_id", d.ID, "err", errString(err))
		}
	}
	switch {
	case sent:
		s.onResult(kind, "sent")
		return nil
	case auth:
		s.onResult(kind, "failed")
		return ErrPushAuth
	case retry:
		s.onResult(kind, "failed")
		return errors.New("push: every device failed, will retry")
	default:
		s.onResult(kind, "failed")
		return nil
	}
}

func (s *PushService) drop(kind, reason string) error {
	s.onResult(kind, reason)
	return nil
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
