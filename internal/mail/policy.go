package mail

import (
	"github.com/barats/xmailman/internal/model"
)

// PostAction is the decision made by the posting policy for an incoming message.
type PostAction int

const (
	PostActionAccept PostAction = iota // deliver to subscribers
	PostActionHold                     // store in moderation queue
	PostActionReject                   // reject with notification
)

// Poster describes a sender's posting standing on a list.
type Poster struct {
	ActiveSubscriber   bool // has an active Subscription on the list
	HasAcceptedPost    bool // the subscription has an archived accepted post
	IsOwner            bool
	IsModerator        bool
	IsDesignatedSender bool
}

// DecidePostAction determines what happens to a message posted to a list,
// based on the list type, moderation settings, and the sender's standing.
//
// Discussion, moderation off: active subscribers can post, non-subscribers
// rejected.
// Discussion, moderation all: all posts held for moderator approval.
// Discussion, moderation first_post: active subscribers without an accepted
// post are held unless they hold a list role.
// Newsletter: only designated senders (owners or allowlist) can post.
func DecidePostAction(l model.List, poster Poster) PostAction {
	switch l.ListType {
	case model.ListTypeDiscussion:
		switch l.Settings.ModerationMode {
		case model.ModerationAll:
			return PostActionHold
		case model.ModerationFirstPost:
			if !poster.ActiveSubscriber {
				return PostActionReject
			}
			if !poster.HasAcceptedPost &&
				!poster.IsOwner && !poster.IsModerator && !poster.IsDesignatedSender {
				return PostActionHold
			}
			return PostActionAccept
		default: // off
			if poster.ActiveSubscriber {
				return PostActionAccept
			}
			return PostActionReject
		}

	case model.ListTypeNewsletter:
		if poster.IsOwner || poster.IsDesignatedSender {
			return PostActionAccept
		}
		return PostActionReject
	}

	return PostActionReject
}
