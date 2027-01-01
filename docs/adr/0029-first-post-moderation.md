# First-post moderation

Discussion lists can hold posts from new subscribers until their first post is
approved, without moderating every post forever.

**Decision — moderation is one mode on Discussion lists.** `ListSettings` has
a single `ModerationMode` (`off`, `first_post`, or `all`) instead of
`ModerationEnabled`. `off` delivers active subscribers' posts directly,
`first_post` holds posts from active subscribers until their first post is
accepted, and `all` holds every post for approval as before. Newsletters are
unaffected, and new lists default to `off`. This supersedes ADR 0004's
description of Discussion lists as having a single moderation toggle while
keeping the list-type model itself unchanged.

**Decision — migrate stored settings and temporarily accept deprecated input
with a warning.** Before list settings are read, startup migration converts
stored `moderation_enabled: true` to `all` and absent/`false` to `off`,
removing the legacy key; rows that already contain a valid `moderation_mode`
are left untouched. New lists default to `off`.

For one deprecation period, legacy inputs are still accepted so existing
configs and scripts keep working:
- the console settings API accepts `moderation_enabled` in the settings object,
  logs a warning, and returns an HTTP `Warning` header;
- `list config` accepts `moderation_enabled=true|false` and warns on stderr;
- `list create` accepts `--moderate` as a deprecated synonym for
  `--moderation-mode all` and warns on stderr;
- admin list creation accepts the old `moderation` boolean and warns.

Legacy values map `true` to `all` and `false` to `off`. If both a legacy value
and `moderation_mode` are supplied, `moderation_mode` wins. Missing mode with
no legacy value defaults to `off`. Only `moderation_mode` is stored and
emitted; the old inputs can be removed in a future release without touching
stored data.

**Decision — acceptance establishes the sender.** `Subscription.FirstPostAt`
records when the subscription's first accepted post was archived. There is no
separate approved-sender table and no new Moderation Action: approving a held
first post already delivers it through the Pipeline, which archives the post
and sets `FirstPostAt`. Reject and Discard do not set it. Unsubscribe and
re-subscribe creates a new Subscription, so the member starts fresh.

Owner, Moderator, and Designated Sender roles are exempt. Non-subscribers and
subscriptions that are not active are rejected under `first_post`; only active
subscribers participate in the rule. Posts accepted while the mode is `off`
also set `FirstPostAt`, so enabling `first_post` later does not hold
established senders. Existing active or disabled subscriptions are backfilled
from the archive at startup, counting only archived posts from the current
subscription (`received_at >= subscription.created_at`) so a member who
unsubscribes and re-subscribes still starts fresh.

**Considered Options**:
- **Two additive booleans alongside `moderation_enabled`** — rejected: it
  leaves a redundant fourth state (`true, true`), awkward precedence in the
  UI/API/CLI, and contradicts the existing enum-based settings
  (`subscription_policy`, `reply_to_mode`, `digest_frequency`).
- **Hard clean break on inputs** — rejected: stored data can migrate, but old
  scripts and API clients would fail or silently lose moderation; a temporary
  input-only alias with a warning is cheap and easy to retire later.
- **Approved-sender table and a separate "approve sender" action** — rejected:
  approving the first post is the natural establishment event, and adding an
  action would touch all three moderation paths for no user benefit.
- **Derive "has posted" from the archive on every decision** — rejected:
  moderation state would depend on mutable archive retention and add a query
  to every post.
- **Moderate for a time window or first N posts** — rejected: more policy
  knobs than a discussion list needs; first post is the simple, predictable
  boundary.
