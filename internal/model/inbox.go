package model

import "time"

// Inbox kinds (notice replies spec 5.5). The push kinds keep their names.
const (
	InboxNoticeNew      = "notice_new"
	InboxNoticeReply    = "notice_reply"
	InboxNoticeReaction = "notice_reaction"
)

// NewInboxItem is one row to write for one receiver.
type NewInboxItem struct {
	UserID, Kind               string
	RoomID, ActorID, MessageID *string
	At                         time.Time
}

// InboxItem is the API shape of one inbox row. Nullable fields serialise as null.
type InboxItem struct {
	ID                string      `json:"id"`
	Kind              string      `json:"kind"`
	RoomID            *string     `json:"room_id"`
	RoomOwnerNickname *string     `json:"room_owner_nickname"`
	Actor             *SenderInfo `json:"actor"`
	ActorCount        int         `json:"actor_count"`
	MessageID         *string     `json:"message_id"`
	NoticeID          *string     `json:"notice_id"` // the top-level notice: message_id itself, or a reply's parent
	Excerpt           *string     `json:"excerpt"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
	Read              bool        `json:"read"`
}

// InboxPage is one page of the inbox, newest first.
type InboxPage struct {
	Items   []InboxItem `json:"items"`
	HasMore bool        `json:"has_more"`
}
