// Package comments owns node progress, linear comments, emoji reactions and image attachments.
package comments

import (
	"time"

	"git.bitnp.net/BITNP/guild-go/internal/users"
)

// Reaction is an aggregated emoji reaction for one comment.
type Reaction struct {
	Emoji       string `json:"emoji"`
	Count       int    `json:"count"`
	ReactedByMe bool   `json:"reactedByMe"`
}

// Attachment is a stored comment image.
type Attachment struct {
	ID          int64  `json:"id"`
	URL         string `json:"url"`
	ContentType string `json:"contentType"`
	SizeBytes   int64  `json:"sizeBytes"`
}

// Mention points to a selected user in the plain-text body. Start and End are
// Unicode code point offsets, with End exclusive.
type Mention struct {
	Subject string `json:"subject"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
}

type CreateRequest struct {
	Body          string    `json:"body"`
	AttachmentIDs []int64   `json:"attachmentIds"`
	Mentions      []Mention `json:"mentions"`
	NotifyQQ      bool      `json:"notifyQQ"`
}

// MentionContext is the minimal live comment view needed for a notification.
type MentionContext struct {
	NodeTitle  string `json:"nodeTitle"`
	SenderName string `json:"senderName"`
}

// Comment is a full comment view.
type Comment struct {
	ID          int64         `json:"id"`
	NodeID      int64         `json:"nodeId"`
	Author      users.Summary `json:"author"`
	Body        string        `json:"body"`
	Mentions    []Mention     `json:"mentions"`
	CreatedAt   time.Time     `json:"createdAt"`
	Attachments []Attachment  `json:"attachments"`
	Reactions   []Reaction    `json:"reactions"`
	CanDelete   bool          `json:"canDelete"`
}

// Preview is the compact latest-comment shape used by child rows and overview.
type Preview struct {
	ID              int64         `json:"id"`
	Author          users.Summary `json:"author"`
	BodyPreview     string        `json:"bodyPreview"`
	CreatedAt       time.Time     `json:"createdAt"`
	ReactionSummary []Reaction    `json:"reactionSummary"`
	AttachmentCount int           `json:"attachmentCount"`
}

// List is a page of comments.
type List struct {
	Items      []Comment `json:"items"`
	HasMore    bool      `json:"hasMore"`
	NextBefore *int64    `json:"nextBefore"`
}

// Recent is one item in the site-wide recent-comment feed.
type Recent struct {
	ID              int64         `json:"id"`
	NodeID          int64         `json:"nodeId"`
	NodeTitle       string        `json:"nodeTitle"`
	RootTitle       string        `json:"rootTitle"`
	Author          users.Summary `json:"author"`
	BodyPreview     string        `json:"bodyPreview"`
	CreatedAt       time.Time     `json:"createdAt"`
	ReactionSummary []Reaction    `json:"reactionSummary"`
}

// Emoji keys accepted by the API.
var EmojiKeys = []string{
	"thumbs_up", "thumbs_down", "laugh", "hooray",
	"confused", "heart", "rocket", "eyes",
}

var emojiOrder = func() map[string]int {
	order := make(map[string]int, len(EmojiKeys))
	for index, key := range EmojiKeys {
		order[key] = index
	}
	return order
}()

// ValidEmoji reports whether key is in the fixed reaction set.
func ValidEmoji(key string) bool {
	_, ok := emojiOrder[key]
	return ok
}
