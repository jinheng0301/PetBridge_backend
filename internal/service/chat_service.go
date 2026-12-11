package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/pkg/lang"
	"github.com/jinheng0301/petbridge/pkg/llm"
)

// Message limits (spec 5.1, 5.2).
const (
	maxTextRunes = 500
	adultBand    = "18_plus"
)

// noticeDailyLimit caps room-scope messages per sender and room per local day (design 5 item 3).
const noticeDailyLimit = 10

// replyDailyLimit caps replies per sender and room per local day (notice replies spec 5.2).
const replyDailyLimit = 30

// enqueueTimeout bounds the hand-off to the queue: a hung Redis must not hold
// the send request; past it the message is translated inline instead.
const enqueueTimeout = 1 * time.Second

// afterCommitTimeout bounds what follows a stored message. It does not depend
// on the request's own deadline: a retry of a stored message publishes nothing,
// so events dropped here would never be sent.
const afterCommitTimeout = 5 * time.Second

var clientMsgIDRE = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// SendInput is the body of POST /rooms/{id}/messages. Polish (text only) asks
// for every receiver's copy to be polished at the sender's cost (spec 5.7).
type SendInput struct {
	ClientMsgID, Kind, Text, PhraseID, Scope, ToUserID string
	Polish                                             bool
	ParentID                                           string // a reply to this room notice; "" for none
}

// ChatService sends and lists room messages (spec 5.2, 5.3).
type ChatService struct {
	tx      TxRunner
	users   UserStore
	members RoomMemberStore
	msgs    MessageStore
	mod     Moderator
	q       TranslateQueue
	inline  *InlinePool
	pub     Publisher
	quota   PolishQuota // nil until WithPolish: polish requests are ignored
	pq      PolishQueue
	flags   ModFlagStore // nil: no review-queue rows are written
	blocks  BlockStore   // nil: blocks are not applied
	notify  Notifier
	now     func() time.Time
	log     *slog.Logger
}

// WithNotifier tells n about every new message (push, B7a spec 6.1).
func (s *ChatService) WithNotifier(n Notifier) *ChatService {
	s.notify = n
	return s
}

// WithModFlags records flagged outgoing messages in the review queue (spec 5.3).
func (s *ChatService) WithModFlags(f ModFlagStore) *ChatService {
	s.flags = f
	return s
}

// WithBlocks applies user blocks to sending and the polish button (spec 6.3).
func (s *ChatService) WithBlocks(b BlockStore) *ChatService {
	s.blocks = b
	return s
}

// PolishQuota charges one polish to a user; *QuotaService implements it.
type PolishQuota interface {
	TakePolish(ctx context.Context, userID string, tz *string) error
}

// WithPolish turns on both polish entry points (spec 5.7).
func (s *ChatService) WithPolish(quota PolishQuota, pq PolishQueue) *ChatService {
	s.quota, s.pq = quota, pq
	return s
}

func NewChatService(tx TxRunner, users UserStore, members RoomMemberStore, msgs MessageStore, mod Moderator,
	q TranslateQueue, inline *InlinePool, pub Publisher, now func() time.Time, log *slog.Logger) *ChatService {
	return &ChatService{tx: tx, users: users, members: members, msgs: msgs, mod: mod, q: q, inline: inline,
		pub: pub, notify: NopNotifier{}, now: now, log: log}
}

// Send stores the message with one delivery per receiver and returns the sender's view.
// A replayed client_msg_id returns the stored message without events or enqueue.
func (s *ChatService) Send(ctx context.Context, userID, roomID string, in SendInput) (model.MessageView, error) {
	body, err := validateSend(&in)
	if err != nil {
		return model.MessageView{}, err
	}

	seated, err := s.members.IsActiveMember(ctx, roomID, userID)
	if err != nil {
		return model.MessageView{}, fmt.Errorf("member check: %w", err)
	}
	if !seated {
		return model.MessageView{}, ErrRoomNotFound
	}
	prof, _, err := s.users.LoadProfile(ctx, userID, false)
	if err != nil {
		return model.MessageView{}, fmt.Errorf("load sender: %w", err)
	}
	srcLang, senderBand := deref(prof.NativeLang), deref(prof.AgeBand)
	var parent *model.ParentInfo
	if in.ParentID != "" {
		if parent, err = s.replyParent(ctx, userID, roomID, in.ParentID); err != nil {
			return model.MessageView{}, err
		}
		in.Polish = false // replies are only translated
	}

	all, err := s.msgs.ActiveRecipients(ctx, roomID)
	if err != nil {
		return model.MessageView{}, fmt.Errorf("recipients: %w", err)
	}
	var receivers []model.Recipient
	var toUser *string
	if in.Scope == model.ScopeDM {
		var peer *model.Recipient
		for i := range all {
			if all[i].UserID == in.ToUserID && in.ToUserID != userID {
				peer = &all[i]
				break
			}
		}
		if peer == nil {
			return model.MessageView{}, &ValidationError{Fields: []string{"to_user_id"}}
		}
		if senderBand != adultBand || peer.AgeBand != adultBand {
			return model.MessageView{}, ErrAgeRestricted
		}
		receivers = []model.Recipient{*peer}
		toUser = &peer.UserID
	} else {
		for _, r := range all {
			if r.UserID != userID {
				receivers = append(receivers, r)
			}
		}
	}
	// Receivers with a block either way get no delivery and no event (spec
	// 6.3). A DM to such a peer is still stored and answered as sent, with no
	// delivery at all, so the sender cannot tell.
	if receivers, err = s.dropBlocked(ctx, userID, receivers); err != nil {
		return model.MessageView{}, err
	}

	var phraseID *string
	if in.Kind == model.KindPhrase {
		phraseID = &in.PhraseID
		if t, ok := PhraseText(in.PhraseID, srcLang); ok {
			body = t
		}
	} else {
		// A text's language is what it is written in, not the sender's
		// native language (language detection spec 6.1). Phrases keep the
		// sender's: they are looked up by id, not translated.
		srcLang = lang.Detect(body, srcLang)
	}

	// A replay returns the stored message before anything is charged (spec 5.2).
	// Two concurrent first sends may both pass this check; the insert below
	// keeps one message, and at most one extra polish is charged.
	if id, err := s.msgs.FindByClientMsgID(ctx, userID, in.ClientMsgID); err == nil {
		views, err := s.msgs.ViewsOf(ctx, id)
		if err != nil {
			return model.MessageView{}, fmt.Errorf("replay views: %w", err)
		}
		return views.Sender, nil
	} else if !errors.Is(err, model.ErrNotFound) {
		return model.MessageView{}, fmt.Errorf("find replay: %w", err)
	}

	// Room notices are capped per sender and room per local day. Replays are
	// answered above and a blocked message is never stored, so neither counts.
	// Replies have an allowance of their own (notice replies spec 5.2).
	if in.Scope == model.ScopeRoom {
		from, to := LocalDayBounds(s.now(), prof.TZ)
		count, limit, reason := s.msgs.CountNotices, noticeDailyLimit, ReasonNoticeDaily
		if parent != nil {
			count, limit, reason = s.msgs.CountReplies, replyDailyLimit, ReasonReplyDaily
		}
		n, err := count(ctx, userID, roomID, from)
		if err != nil {
			return model.MessageView{}, fmt.Errorf("count notices: %w", err)
		}
		if n >= limit {
			return model.MessageView{}, &RateLimitedError{RetryAfter: to.Sub(s.now()), Reason: reason}
		}
	}

	// Moderation runs before anything is charged (spec 5.4). Phrases are our
	// own templates and skip it. A blocked message is not stored, so a retry
	// with the same client_msg_id is checked (and blocked) again.
	var res ModResult
	if in.Kind != model.KindPhrase {
		if res, err = s.mod.CheckOutgoing(ctx, body, srcLang); err != nil {
			return model.MessageView{}, fmt.Errorf("moderate outgoing: %w", err)
		}
	}
	if res.Verdict != ModPass {
		s.log.Info("outgoing message flagged by moderation", "room_id", roomID, "user_id", userID,
			"verdict", verdictStatus(res.Verdict), "terms", len(res.Terms))
	}
	if res.Verdict == ModBlock {
		f := newFlag(model.StageOutgoing, res, userID)
		f.RoomID, f.Text = &roomID, &body
		recordFlag(ctx, s.flags, s.log, f)
		return model.MessageView{}, &ContentBlockedError{}
	}

	id, err := uuid.NewV7()
	if err != nil {
		return model.MessageView{}, fmt.Errorf("message id: %w", err)
	}
	polishOn, err := s.senderPolish(ctx, userID, prof.TZ, in, body)
	if err != nil {
		return model.MessageView{}, err
	}
	m := model.NewMessage{ID: id.String(), RoomID: roomID, SenderID: userID, Scope: in.Scope, ToUserID: toUser,
		Kind: in.Kind, PhraseID: phraseID, SrcLang: srcLang, Body: body, ClientMsgID: in.ClientMsgID, PolishRequested: polishOn,
		ModStatus: verdictStatus(res.Verdict)}
	if parent != nil {
		m.ParentID = &in.ParentID
	}
	var polishBy *string
	if polishOn {
		polishBy = &userID
	}
	ds := deliveriesFor(m, receivers, polishBy)

	var replayID string
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		inserted, err := s.msgs.InsertMessage(ctx, m)
		if err != nil {
			return fmt.Errorf("insert message: %w", err)
		}
		if !inserted {
			replayID, err = s.msgs.FindByClientMsgID(ctx, userID, in.ClientMsgID)
			if err != nil {
				return fmt.Errorf("find replay: %w", err)
			}
			return nil
		}
		if err := s.msgs.InsertDeliveries(ctx, m.ID, ds); err != nil {
			return fmt.Errorf("insert deliveries: %w", err)
		}
		return nil
	})
	if err != nil {
		return model.MessageView{}, err
	}

	if replayID != "" {
		views, err := s.msgs.ViewsOf(ctx, replayID)
		if err != nil {
			return model.MessageView{}, fmt.Errorf("replay views: %w", err)
		}
		return views.Sender, nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), afterCommitTimeout)
	defer cancel()
	if res.Verdict == ModReview {
		f := newFlag(model.StageOutgoing, res, userID)
		f.RoomID, f.MessageID = &roomID, &m.ID
		recordFlag(ctx, s.flags, s.log, f)
	}

	views, err := s.msgs.ViewsOf(ctx, m.ID)
	if err != nil {
		s.startTranslation(ctx, m.ID, ds) // nothing to publish, but do not leave it to the sweep
		return model.MessageView{}, fmt.Errorf("message views: %w", err)
	}
	for _, r := range receivers {
		if v, ok := views.Receivers[r.UserID]; ok {
			s.pub.Publish(ctx, messageEvent(EventMessageNew, v, r.UserID))
		}
	}
	s.pub.Publish(ctx, messageEvent(EventMessageNew, views.Sender, userID))
	if parent != nil {
		// A reply tells only the poster, and is not a letter (spec 5.2).
		if parent.SenderID != userID && slices.ContainsFunc(receivers, func(r model.Recipient) bool { return r.UserID == parent.SenderID }) {
			s.notify.Reply(ctx, roomID, m.ID, userID, parent.SenderID)
		}
	} else if len(receivers) > 0 {
		ids := make([]string, len(receivers))
		for i, r := range receivers {
			ids[i] = r.UserID
		}
		s.notify.Letter(ctx, roomID, m.ID, userID, ids, in.Scope == model.ScopeDM)
	}

	s.startTranslation(ctx, m.ID, ds)
	if polishOn {
		for _, r := range receivers {
			if v, ok := views.Receivers[r.UserID]; ok && v.Delivery != nil &&
				v.Delivery.TranslationStatus == model.TranslationDone && v.Delivery.PolishStatus == model.PolishPending {
				s.enqueuePolish(ctx, v.Delivery.ID)
			}
		}
	}
	return views.Sender, nil
}

// startTranslation queues the message when a delivery needs AI, or translates
// it in this process when the queue is unavailable.
func (s *ChatService) startTranslation(ctx context.Context, messageID string, ds []model.NewDelivery) {
	if !hasPending(ds) {
		return
	}
	ectx, cancel := context.WithTimeout(ctx, enqueueTimeout)
	err := s.q.EnqueueTranslate(ectx, messageID, "")
	cancel()
	if err != nil && !s.inline.TryRun(messageID) {
		s.log.Warn("translation left for the sweep: enqueue failed and inline pool full",
			"message_id", messageID, "err", err)
	}
}

// dropBlocked removes the receivers that have a block with the sender in either direction.
func (s *ChatService) dropBlocked(ctx context.Context, senderID string, receivers []model.Recipient) ([]model.Recipient, error) {
	if s.blocks == nil || len(receivers) == 0 {
		return receivers, nil
	}
	ids := make([]string, len(receivers))
	for i, r := range receivers {
		ids[i] = r.UserID
	}
	blocked, err := s.blocks.BlockedAmong(ctx, senderID, ids)
	if err != nil {
		return nil, fmt.Errorf("blocked receivers: %w", err)
	}
	if len(blocked) == 0 {
		return receivers, nil
	}
	kept := make([]model.Recipient, 0, len(receivers))
	for _, r := range receivers {
		if !blocked[r.UserID] {
			kept = append(kept, r)
		}
	}
	return kept, nil
}

// senderPolish decides the sender toggle: text only, free for very short
// text, otherwise one charge to the sender. Running out of quota does not
// refuse the message (polish_requested=false tells the client why).
func (s *ChatService) senderPolish(ctx context.Context, userID string, tz *string, in SendInput, body string) (bool, error) {
	if !in.Polish || in.Kind != model.KindText || s.quota == nil {
		return false, nil
	}
	if llm.TooShortToPolish(body) {
		return true, nil
	}
	err := s.quota.TakePolish(ctx, userID, tz)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, ErrQuotaExceeded):
		return false, nil
	default:
		return false, fmt.Errorf("polish quota: %w", err)
	}
}

// enqueuePolish hands one polish to the queue; a failure leaves it pending
// for the sweep (no in-process polishing).
func (s *ChatService) enqueuePolish(ctx context.Context, deliveryID string) {
	ectx, cancel := context.WithTimeout(ctx, enqueueTimeout)
	defer cancel()
	if err := s.pq.EnqueuePolish(ectx, deliveryID, ""); err != nil {
		s.log.Warn("polish left for the sweep: enqueue failed", "delivery_id", deliveryID, "err", err)
	}
}

// Polish is the receiver's button (POST /deliveries/{id}/polish). The row is
// claimed and the quota charged in one transaction, so repeated or concurrent
// taps charge once, and a refused charge leaves the row as it was.
func (s *ChatService) Polish(ctx context.Context, userID, deliveryID string) (model.MessageView, error) {
	w, err := s.msgs.PolishWork(ctx, deliveryID)
	if errors.Is(err, model.ErrNotFound) || (err == nil && w.ReceiverID != userID) {
		return model.MessageView{}, ErrDeliveryNotFound
	}
	if err != nil {
		return model.MessageView{}, fmt.Errorf("polish work: %w", err)
	}
	seated, err := s.members.IsActiveMember(ctx, w.RoomID, userID)
	if err != nil {
		return model.MessageView{}, fmt.Errorf("member check: %w", err)
	}
	// A copy hidden by moderation does not exist for its receiver. This runs
	// before the claim: ClaimPolish does not look at mod_status, and the
	// charge must not happen (spec 5.8).
	if !seated || w.ModStatus == model.ModBlock {
		return model.MessageView{}, ErrDeliveryNotFound
	}
	if w.IsReply { // replies are only translated (notice replies spec 5.1)
		return model.MessageView{}, &ValidationError{Fields: []string{"id"}}
	}
	// Nor does a copy from someone with a block either way (spec 6.3).
	blocked, err := blockedBetween(ctx, s.blocks, w.SenderID, userID)
	if err != nil {
		return model.MessageView{}, fmt.Errorf("block check: %w", err)
	}
	if blocked {
		return model.MessageView{}, ErrDeliveryNotFound
	}
	if w.PolishStatus != model.PolishNone {
		return s.receiverView(ctx, w.MessageID, userID)
	}
	if w.Kind != model.KindText || w.TranslationStatus != model.TranslationDone || w.BaseText == nil || s.quota == nil {
		return model.MessageView{}, ErrPolishNotReady
	}

	prof, _, err := s.users.LoadProfile(ctx, userID, false)
	if err != nil {
		return model.MessageView{}, fmt.Errorf("load receiver: %w", err)
	}
	short := llm.TooShortToPolish(*w.BaseText)
	// The claim and the charge share one transaction. The claim's row lock
	// holds a concurrent tap until this one ends: after a commit it sees
	// pending and returns that; after a refused charge (rolled back) it finds
	// none and is charged itself. So a tap never reports a pending that is
	// later undone, and the status only moves forward.
	now := s.now()
	claimed := false
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		ok, err := s.msgs.ClaimPolish(ctx, deliveryID, userID, now)
		if err != nil {
			return fmt.Errorf("claim polish: %w", err)
		}
		if !ok { // another tap already claimed it
			return nil
		}
		claimed = true
		if short { // nothing to rewrite: done at once, free
			if _, err := s.msgs.SetPolish(ctx, deliveryID, w.BaseText, model.PolishDone, now); err != nil {
				return fmt.Errorf("set polish: %w", err)
			}
			return nil
		}
		return s.quota.TakePolish(ctx, userID, prof.TZ)
	})
	if err != nil {
		if errors.Is(err, ErrQuotaExceeded) {
			return model.MessageView{}, err
		}
		return model.MessageView{}, fmt.Errorf("polish button: %w", err)
	}
	if claimed && !short {
		s.enqueuePolish(ctx, deliveryID)
	}
	return s.receiverView(ctx, w.MessageID, userID)
}

func (s *ChatService) receiverView(ctx context.Context, messageID, userID string) (model.MessageView, error) {
	views, err := s.msgs.ViewsOf(ctx, messageID)
	if err != nil {
		return model.MessageView{}, fmt.Errorf("message views: %w", err)
	}
	v, ok := views.Receivers[userID]
	if !ok {
		return model.MessageView{}, ErrDeliveryNotFound
	}
	return v, nil
}

// validateSend normalises in (trimmed text, default scope) and returns the
// body of a text message. It reports the first invalid field.
func validateSend(in *SendInput) (string, error) {
	bad := func(f string) (string, error) { return "", &ValidationError{Fields: []string{f}} }
	if !clientMsgIDRE.MatchString(in.ClientMsgID) {
		return bad("client_msg_id")
	}
	if in.Kind != model.KindText && in.Kind != model.KindPhrase {
		return bad("kind")
	}
	if in.Scope == "" {
		in.Scope = model.ScopeRoom
	}
	if in.Scope != model.ScopeRoom && in.Scope != model.ScopeDM {
		return bad("scope")
	}
	// A reply is a text under a room notice (notice replies spec 5.1).
	if in.ParentID != "" && (in.Scope != model.ScopeRoom || in.Kind != model.KindText) {
		return bad("parent_id")
	}
	if in.Kind == model.KindText {
		in.Text = strings.TrimSpace(in.Text)
		if n := utf8.RuneCountInString(in.Text); n < 1 || n > maxTextRunes {
			return bad("text")
		}
		return in.Text, nil
	}
	if _, ok := PhraseText(in.PhraseID, "en"); !ok {
		return bad("phrase_id")
	}
	return "", nil
}

// deliveriesFor decides each receiver's row: done when no AI is needed, else
// pending. With polishBy set, every row's polish is pending under polishBy,
// except a row whose base is already known and too short: that one is done
// with the base as its polished text.
func deliveriesFor(m model.NewMessage, receivers []model.Recipient, polishBy *string) []model.NewDelivery {
	trivial := m.Kind == model.KindText && nothingToTranslate(m.Body)
	ds := make([]model.NewDelivery, 0, len(receivers))
	for _, r := range receivers {
		d := model.NewDelivery{ReceiverID: r.UserID, TargetLang: r.NativeLang,
			TranslationStatus: model.TranslationPending, PolishStatus: model.PolishNone}
		var base string
		done := false
		switch {
		case m.Kind == model.KindPhrase:
			base, done = PhraseText(*m.PhraseID, r.NativeLang)
		case r.NativeLang == m.SrcLang || trivial:
			base, done = m.Body, true
		}
		if done {
			d.BaseText, d.TranslationStatus = &base, model.TranslationDone
		}
		if polishBy != nil {
			d.PolishStatus, d.PolishBy = model.PolishPending, polishBy
			if done && llm.TooShortToPolish(base) {
				b := base
				d.PolishStatus, d.PolishedText = model.PolishDone, &b
			}
		}
		ds = append(ds, d)
	}
	return ds
}

func hasPending(ds []model.NewDelivery) bool {
	for _, d := range ds {
		if d.TranslationStatus == model.TranslationPending {
			return true
		}
	}
	return false
}

// nothingToTranslate reports a non-empty text made only of whitespace,
// punctuation, symbols (emoji) and joiners/combining marks.
func nothingToTranslate(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsSpace(r) && !unicode.In(r, unicode.P, unicode.S, unicode.Cf, unicode.Mn, unicode.Me) {
			return false
		}
	}
	return true
}

// List returns one page of the messages the caller sent or received in the room.
func (s *ChatService) List(ctx context.Context, userID, roomID string, q model.PageQuery) (model.MessagePage, error) {
	if err := validatePage(userID, q); err != nil {
		return model.MessagePage{}, err
	}
	if q.Limit == 0 {
		q.Limit = model.DefaultPageLimit
	}
	seated, err := s.members.IsActiveMember(ctx, roomID, userID)
	if err != nil {
		return model.MessagePage{}, fmt.Errorf("member check: %w", err)
	}
	if !seated {
		return model.MessagePage{}, ErrRoomNotFound
	}
	items, more, err := s.msgs.ListForViewer(ctx, roomID, userID, q)
	if err != nil {
		return model.MessagePage{}, fmt.Errorf("list messages: %w", err)
	}
	if items == nil {
		items = []model.MessageView{}
	}
	return model.MessagePage{Items: items, HasMore: more}, nil
}

// validatePage checks a history query's cursor, limit and filters.
func validatePage(userID string, q model.PageQuery) error {
	bad := func(f string) error {
		return &ValidationError{Fields: []string{f}}
	}
	switch {
	case q.Before != "" && q.After != "":
		return bad("before")
	case q.Before != "" && !isUUID(q.Before):
		return bad("before")
	case q.After != "" && !isUUID(q.After):
		return bad("after")
	case q.Limit < 0 || q.Limit > model.MaxPageLimit:
		return bad("limit")
	case q.Scope != "" && q.PeerID != "":
		return bad("peer_id")
	case q.Scope != "" && q.Scope != model.ScopeRoom:
		return bad("scope")
	case q.PeerID != "" && (!isUUID(q.PeerID) || strings.EqualFold(q.PeerID, userID)):
		return bad("peer_id")
	}
	return nil
}

// Replies lists one page of the replies to a notice in the room, ascending by id.
func (s *ChatService) Replies(ctx context.Context, userID, roomID, parentID string, q model.PageQuery) (model.MessagePage, error) {
	if q.Scope != "" || q.PeerID != "" {
		return model.MessagePage{}, &ValidationError{Fields: []string{"scope"}}
	}
	if !isUUID(parentID) {
		return model.MessagePage{}, ErrMessageNotFound
	}
	q.Scope = model.ScopeRoom // validated like a notice list, then dropped by the repository
	if err := validatePage(userID, q); err != nil {
		return model.MessagePage{}, err
	}
	if q.Limit == 0 {
		q.Limit = model.DefaultPageLimit
	}
	seated, err := s.members.IsActiveMember(ctx, roomID, userID)
	if err != nil {
		return model.MessagePage{}, fmt.Errorf("member check: %w", err)
	}
	if !seated {
		return model.MessagePage{}, ErrRoomNotFound
	}
	items, more, err := s.msgs.ListReplies(ctx, roomID, parentID, userID, q)
	if err != nil {
		return model.MessagePage{}, fmt.Errorf("list replies: %w", err)
	}
	if items == nil {
		items = []model.MessageView{}
	}
	return model.MessagePage{Items: items, HasMore: more}, nil
}

// replyParent checks that parentID is a live top-level notice of roomID that
// userID can see (notice replies spec 5.1).
func (s *ChatService) replyParent(ctx context.Context, userID, roomID, parentID string) (*model.ParentInfo, error) {
	pi, err := s.msgs.ParentOf(ctx, parentID, userID)
	if errors.Is(err, model.ErrNotFound) {
		return nil, ErrMessageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("reply parent: %w", err)
	}
	if pi.Scope != model.ScopeRoom || pi.ParentID != nil || pi.RoomID != roomID {
		return nil, &ValidationError{Fields: []string{"parent_id"}}
	}
	if pi.ModStatus == model.ModBlock {
		return nil, ErrMessageNotFound
	}
	return &pi, nil
}

// isUUID accepts only the canonical 36-character form the repositories expect.
func isUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil && len(s) == 36
}
