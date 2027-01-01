package mail

import (
	"testing"

	"github.com/barats/xmailman/internal/model"
)

func testList(listType model.ListType, mode model.ModerationMode) model.List {
	return model.List{
		ListName: "dev",
		Domain:   "example.com",
		ListType: listType,
		Settings: model.ListSettings{
			ModerationMode: mode,
		},
	}
}

func TestDecidePostAction_Discussion(t *testing.T) {
	l := testList(model.ListTypeDiscussion, model.ModerationOff)

	if got := DecidePostAction(l, Poster{ActiveSubscriber: true}); got != PostActionAccept {
		t.Errorf("subscriber post: got %v, want Accept", got)
	}
	if got := DecidePostAction(l, Poster{}); got != PostActionReject {
		t.Errorf("non-subscriber post: got %v, want Reject", got)
	}
}

func TestDecidePostAction_DiscussionModerated(t *testing.T) {
	l := testList(model.ListTypeDiscussion, model.ModerationAll)

	if got := DecidePostAction(l, Poster{ActiveSubscriber: true}); got != PostActionHold {
		t.Errorf("subscriber post (moderated): got %v, want Hold", got)
	}
	if got := DecidePostAction(l, Poster{}); got != PostActionHold {
		t.Errorf("non-subscriber post (moderated): got %v, want Hold", got)
	}
}

func TestDecidePostAction_DiscussionFirstPost(t *testing.T) {
	l := testList(model.ListTypeDiscussion, model.ModerationFirstPost)

	cases := []struct {
		name   string
		poster Poster
		want   PostAction
	}{
		{"active without accepted post", Poster{ActiveSubscriber: true}, PostActionHold},
		{"active with accepted post", Poster{ActiveSubscriber: true, HasAcceptedPost: true}, PostActionAccept},
		{"owner exempt", Poster{ActiveSubscriber: true, IsOwner: true}, PostActionAccept},
		{"moderator exempt", Poster{ActiveSubscriber: true, IsModerator: true}, PostActionAccept},
		{"designated sender exempt", Poster{ActiveSubscriber: true, IsDesignatedSender: true}, PostActionAccept},
		{"pending/non-active subscriber", Poster{}, PostActionReject},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DecidePostAction(l, tc.poster); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDecidePostAction_Newsletter(t *testing.T) {
	l := testList(model.ListTypeNewsletter, model.ModerationOff)

	if got := DecidePostAction(l, Poster{IsOwner: true}); got != PostActionAccept {
		t.Errorf("owner post: got %v, want Accept", got)
	}
	if got := DecidePostAction(l, Poster{IsDesignatedSender: true}); got != PostActionAccept {
		t.Errorf("designated sender post: got %v, want Accept", got)
	}
	if got := DecidePostAction(l, Poster{ActiveSubscriber: true}); got != PostActionReject {
		t.Errorf("subscriber post to newsletter: got %v, want Reject", got)
	}
	if got := DecidePostAction(l, Poster{}); got != PostActionReject {
		t.Errorf("random post to newsletter: got %v, want Reject", got)
	}
}
