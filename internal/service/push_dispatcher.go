package service

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

// PushQueue hands push and widget-refresh jobs to the worker.
type PushQueue interface {
	EnqueuePush(ctx context.Context, j model.PushJob, taskID string) error
	EnqueueWidget(ctx context.Context, j model.WidgetJob, taskID string, at time.Time) error
}

// Notifier is told about committed events that may notify people (B7a spec 6.1, 8.1).
// Implementations never fail the caller and return within about a second.
type Notifier interface {
	Letter(ctx context.Context, roomID, messageID, senderID string, receiverIDs []string, dm bool)
	Joined(ctx context.Context, roomID, ownerID, joinerID string, others, holders []string, at time.Time)
	Left(ctx context.Context, roomID, leaverID string, remaining []string, at time.Time)
	Kicked(ctx context.Context, roomID, ownerID, targetID string, remaining []string, at time.Time)
	Dissolved(ctx context.Context, roomID, ownerID string, removed []string, at time.Time)
	CheckedIn(ctx context.Context, roomID, actorID, actorDay string, pending []string)
	// Leaving / Returned: actorID asked to delete their account / restored it (B7b spec 7).
	Leaving(ctx context.Context, roomID, actorID string, others []string, at time.Time)
	Returned(ctx context.Context, roomID, actorID string, others []string, at time.Time)
	// Reply: senderID replied to a notice of parentSenderID (notice replies spec 5.2).
	Reply(ctx context.Context, roomID, replyID, senderID, parentSenderID string)
	// Reacted: actorID put a reaction on ownerID's notice; inbox only, no push (spec 5.4).
	Reacted(ctx context.Context, roomID, messageID, actorID, ownerID string)
}

// NopNotifier notifies nobody; services use it until WithNotifier is called.
type NopNotifier struct{}

func (NopNotifier) Letter(context.Context, string, string, string, []string, bool)                {}
func (NopNotifier) Joined(context.Context, string, string, string, []string, []string, time.Time) {}
func (NopNotifier) Left(context.Context, string, string, []string, time.Time)                     {}
func (NopNotifier) Kicked(context.Context, string, string, string, []string, time.Time)           {}
func (NopNotifier) Dissolved(context.Context, string, string, []string, time.Time)                {}
func (NopNotifier) CheckedIn(context.Context, string, string, string, []string)                   {}
func (NopNotifier) Leaving(context.Context, string, string, []string, time.Time)                  {}
func (NopNotifier) Returned(context.Context, string, string, []string, time.Time)                 {}
func (NopNotifier) Reply(context.Context, string, string, string, string)                          {}
func (NopNotifier) Reacted(context.Context, string, string, string, string)                        {}

// PushDispatcher is the api-side Notifier: it drops receivers with a block
// either way with the actor, adds the actor's nickname and enqueues one job
// per receiver. One call spends at most enqueueTimeout and gives up on the
// first enqueue error (Redis is down; the rest would fail the same way).
type PushDispatcher struct {
	users  UserStore
	blocks BlockStore
	q      PushQueue
	gate   PushGate
	now    func() time.Time
	log    *slog.Logger

	inbox    InboxStore    // nil: no inbox rows are written
	reactors ReactionStore // counts a notice's reactors for its inbox row
	pub      Publisher     // inbox.new
}

// inboxTimeout bounds one inbox write. It has its own deadline: the push
// batch's may already be spent on a hung Redis (notice replies spec 5.5).
const inboxTimeout = 2 * time.Second

// WithInbox also writes every event except DMs to the receivers' inbox, before
// and apart from the push, and tells them with inbox.new (spec 5.5).
func (d *PushDispatcher) WithInbox(s InboxStore, reactors ReactionStore, pub Publisher) *PushDispatcher {
	d.inbox, d.reactors, d.pub = s, reactors, pub
	return d
}

// item is one inbox row for each of users.
func item(kind, roomID, actorID string, messageID *string, at time.Time, users []string) []model.NewInboxItem {
	out := make([]model.NewInboxItem, len(users))
	for i, u := range users {
		out[i] = model.NewInboxItem{UserID: u, Kind: kind, RoomID: &roomID, ActorID: &actorID, MessageID: messageID, At: at}
	}
	return out
}

// writeInbox stores items and announces each. A failure is only logged.
func (d *PushDispatcher) writeInbox(ctx context.Context, items []model.NewInboxItem) {
	if d.inbox == nil || len(items) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), inboxTimeout)
	defer cancel()
	ids, err := d.inbox.Insert(ctx, items)
	if err != nil {
		d.log.Warn("inbox: write failed", "kind", items[0].Kind, "err", err.Error())
		return
	}
	for i, id := range ids {
		d.announce(ctx, items[i].UserID, id, items[i].Kind)
	}
}

func (d *PushDispatcher) announce(ctx context.Context, userID, id, kind string) {
	if d.pub != nil {
		d.pub.Publish(ctx, Event{Type: EventInboxNew, Kind: KindPersonal, To: []string{userID},
			Data: map[string]any{"id": id, "kind": kind}})
	}
}

func NewPushDispatcher(users UserStore, blocks BlockStore, q PushQueue, gate PushGate,
	now func() time.Time, log *slog.Logger) *PushDispatcher {
	return &PushDispatcher{users: users, blocks: blocks, q: q, gate: gate, now: now, log: log}
}

// batch is one call's enqueues: a shared deadline and stop-at-first-error.
type batch struct {
	ctx    context.Context
	d      *PushDispatcher
	failed bool
}

func (d *PushDispatcher) start(ctx context.Context) (*batch, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), enqueueTimeout)
	return &batch{ctx: ctx, d: d}, cancel
}

func (b *batch) push(j model.PushJob, eventKey string) {
	if b.failed {
		return
	}
	if err := b.d.q.EnqueuePush(b.ctx, j, "push:"+j.Kind+":"+eventKey+":"+j.UserID); err != nil {
		b.fail(err)
	}
}

// widget enqueues a refresh now when the user's 5-minute window opens, or
// one at the window's end when it is already open (spec 8.1).
func (b *batch) widget(userID, roomID string) {
	if b.failed {
		return
	}
	j := model.WidgetJob{UserID: userID, RoomID: roomID}
	now := b.d.now()
	first, endsAt, err := b.d.gate.WidgetWindow(b.ctx, userID, roomID, now)
	id := fmt.Sprintf("push:widget:%s:%s:%d", userID, roomID, now.UnixMilli())
	var at time.Time
	if err == nil && !first {
		id, at = fmt.Sprintf("push:widget:trail:%s:%s:%d", userID, roomID, endsAt.Unix()), endsAt
	}
	if err := b.d.q.EnqueueWidget(b.ctx, j, id, at); err != nil {
		b.fail(err)
	}
}

func (b *batch) fail(err error) {
	b.failed = true
	b.d.log.Warn("push: enqueue failed, skipping the rest of this event", "err", err.Error())
}

// reachable returns ids without anyone who has a block either way with
// actorID. ok is false when blocks cannot be read: then nobody is notified.
func (d *PushDispatcher) reachable(ctx context.Context, actorID string, ids []string) ([]string, bool) {
	var others []string
	for _, id := range ids {
		if id != actorID && !slices.Contains(others, id) {
			others = append(others, id)
		}
	}
	if len(others) == 0 {
		return nil, true
	}
	blocked, err := d.blocks.BlockedAmong(ctx, actorID, others)
	if err != nil {
		d.log.Warn("push: block lookup failed, notifying nobody", "err", err.Error())
		return nil, false
	}
	out := others[:0]
	for _, id := range others {
		if !blocked[id] {
			out = append(out, id)
		}
	}
	return out, true
}

func (d *PushDispatcher) nickname(ctx context.Context, userID string) string {
	p, _, err := d.users.LoadProfile(ctx, userID, false)
	if err != nil || p.Nickname == nil {
		return ""
	}
	return *p.Nickname
}

func (d *PushDispatcher) Letter(ctx context.Context, roomID, messageID, senderID string, receiverIDs []string, dm bool) {
	b, cancel := d.start(ctx)
	defer cancel()
	to, ok := d.reachable(b.ctx, senderID, receiverIDs)
	if !ok || len(to) == 0 {
		return
	}
	var peer *string
	if dm {
		peer = &senderID
	} else {
		d.writeInbox(ctx, item(model.InboxNoticeNew, roomID, senderID, &messageID, d.now(), to))
	}
	name := d.nickname(b.ctx, senderID)
	for _, u := range to {
		b.push(model.PushJob{Kind: PushMessage, UserID: u, RoomID: roomID, ActorID: senderID, ActorNickname: name,
			PeerID: peer, EventAt: d.now()}, messageID)
		b.widget(u, roomID)
	}
}

func (d *PushDispatcher) Joined(ctx context.Context, roomID, ownerID, joinerID string, others, holders []string, at time.Time) {
	b, cancel := d.start(ctx)
	defer cancel()
	key := fmt.Sprintf("%s:%s:%d", roomID, joinerID, at.UnixMilli())
	if to, ok := d.reachable(b.ctx, joinerID, others); ok && len(to) > 0 {
		d.writeInbox(ctx, item(PushMemberJoined, roomID, joinerID, nil, at, to))
		name := d.nickname(b.ctx, joinerID)
		for _, u := range to {
			b.push(model.PushJob{Kind: PushMemberJoined, UserID: u, RoomID: roomID, ActorID: joinerID,
				ActorNickname: name, EventAt: at}, key)
			b.widget(u, roomID)
		}
	}
	var holding []string
	for _, h := range holders {
		if h != joinerID {
			holding = append(holding, h)
		}
	}
	if to, ok := d.reachable(b.ctx, ownerID, holding); ok {
		d.writeInbox(ctx, item(PushCodeVoid, roomID, ownerID, nil, at, to))
		for _, u := range to {
			b.push(model.PushJob{Kind: PushCodeVoid, UserID: u, RoomID: roomID, ActorID: ownerID, EventAt: at}, key)
		}
	}
}

func (d *PushDispatcher) Left(ctx context.Context, roomID, leaverID string, remaining []string, _ time.Time) {
	b, cancel := d.start(ctx)
	defer cancel()
	if to, ok := d.reachable(b.ctx, leaverID, remaining); ok {
		for _, u := range to {
			b.widget(u, roomID)
		}
	}
}

func (d *PushDispatcher) Kicked(ctx context.Context, roomID, ownerID, targetID string, remaining []string, at time.Time) {
	b, cancel := d.start(ctx)
	defer cancel()
	if to, ok := d.reachable(b.ctx, ownerID, []string{targetID}); ok && len(to) == 1 {
		d.writeInbox(ctx, item(PushKicked, roomID, ownerID, nil, at, to))
		b.push(model.PushJob{Kind: PushKicked, UserID: targetID, RoomID: roomID, ActorID: ownerID, EventAt: at},
			fmt.Sprintf("%s:%s:%d", roomID, targetID, at.UnixMilli()))
		b.widget(targetID, roomID)
	}
	// The others only refresh their Widget; the target is whose change it is.
	if to, ok := d.reachable(b.ctx, targetID, remaining); ok {
		for _, u := range to {
			b.widget(u, roomID)
		}
	}
}

func (d *PushDispatcher) Dissolved(ctx context.Context, roomID, ownerID string, removed []string, at time.Time) {
	b, cancel := d.start(ctx)
	defer cancel()
	to, ok := d.reachable(b.ctx, ownerID, removed)
	if !ok {
		return
	}
	d.writeInbox(ctx, item(PushDissolved, roomID, ownerID, nil, at, to))
	key := fmt.Sprintf("%s:%d", roomID, at.UnixMilli())
	for _, u := range to {
		b.push(model.PushJob{Kind: PushDissolved, UserID: u, RoomID: roomID, ActorID: ownerID, EventAt: at}, key)
		b.widget(u, roomID)
	}
}

func (d *PushDispatcher) CheckedIn(ctx context.Context, roomID, actorID, actorDay string, pending []string) {
	b, cancel := d.start(ctx)
	defer cancel()
	to, ok := d.reachable(b.ctx, actorID, pending)
	if !ok || len(to) == 0 {
		return
	}
	d.writeInbox(ctx, item(PushCheckinNudge, roomID, actorID, nil, d.now(), to))
	name := d.nickname(b.ctx, actorID)
	key := roomID + ":" + actorID + ":" + actorDay
	for _, u := range to {
		b.push(model.PushJob{Kind: PushCheckinNudge, UserID: u, RoomID: roomID, ActorID: actorID,
			ActorNickname: name, EventAt: d.now()}, key)
	}
}

func (d *PushDispatcher) Leaving(ctx context.Context, roomID, actorID string, others []string, at time.Time) {
	d.account(ctx, PushMemberLeaving, roomID, actorID, others, at)
}

func (d *PushDispatcher) Returned(ctx context.Context, roomID, actorID string, others []string, at time.Time) {
	d.account(ctx, PushMemberReturned, roomID, actorID, others, at)
}

// account tells the actor's roommates about a deletion request or restore.
func (d *PushDispatcher) account(ctx context.Context, kind, roomID, actorID string, others []string, at time.Time) {
	b, cancel := d.start(ctx)
	defer cancel()
	to, ok := d.reachable(b.ctx, actorID, others)
	if !ok || len(to) == 0 {
		return
	}
	d.writeInbox(ctx, item(kind, roomID, actorID, nil, at, to))
	name := d.nickname(b.ctx, actorID)
	key := fmt.Sprintf("%s:%s:%d", roomID, actorID, at.UnixMilli())
	for _, u := range to {
		b.push(model.PushJob{Kind: kind, UserID: u, RoomID: roomID, ActorID: actorID, ActorNickname: name, EventAt: at}, key)
	}
}

// Reply tells the poster about a reply: inbox and push, no Widget refresh
// (a reply is not the latest letter; notice replies spec 5.2).
func (d *PushDispatcher) Reply(ctx context.Context, roomID, replyID, senderID, parentSenderID string) {
	b, cancel := d.start(ctx)
	defer cancel()
	to, ok := d.reachable(b.ctx, senderID, []string{parentSenderID})
	if !ok || len(to) == 0 {
		return
	}
	d.writeInbox(ctx, item(model.InboxNoticeReply, roomID, senderID, &replyID, d.now(), to))
	name := d.nickname(b.ctx, senderID)
	b.push(model.PushJob{Kind: PushReply, UserID: parentSenderID, RoomID: roomID, ActorID: senderID,
		ActorNickname: name, EventAt: d.now()}, replyID)
}

// Reacted keeps the owner's one inbox row for the notice's reactions up to
// date. Reactions are not pushed (spec 5.4, 5.5).
func (d *PushDispatcher) Reacted(ctx context.Context, roomID, messageID, actorID, ownerID string) {
	if d.inbox == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), inboxTimeout)
	defer cancel()
	to, ok := d.reachable(ctx, actorID, []string{ownerID})
	if !ok || len(to) == 0 {
		return
	}
	n, err := d.reactors.DistinctReactors(ctx, messageID, ownerID)
	if err != nil {
		d.log.Warn("inbox: reactor count failed", "err", err.Error())
		return
	}
	id, err := d.inbox.UpsertReaction(ctx, ownerID, roomID, messageID, actorID, max(n, 1), d.now())
	if err != nil {
		d.log.Warn("inbox: reaction write failed", "err", err.Error())
		return
	}
	d.announce(ctx, ownerID, id, model.InboxNoticeReaction)
}
