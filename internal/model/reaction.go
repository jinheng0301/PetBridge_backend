package model

// Reactions are stored by short name and shown as these emoji, in this order
// (notice replies spec 5.4).
var ReactionEmojis = []string{"thumbs_up", "heart", "joy", "wow", "sad", "pray"}

// IsReaction reports whether name is one of ReactionEmojis.
func IsReaction(name string) bool {
	for _, e := range ReactionEmojis {
		if e == name {
			return true
		}
	}
	return false
}

// ReactionCount is how many people the viewer can see put one emoji on a notice.
type ReactionCount struct {
	Emoji string `json:"emoji"`
	Count int    `json:"count"`
	Mine  bool   `json:"mine"`
}
