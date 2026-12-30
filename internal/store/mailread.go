package store

import (
	"context"
	"fmt"

	bolt "go.etcd.io/bbolt"
)

// ActReadMail is reading the mail of the crew member or user Object.Name,
// or acknowledging it, as the store's records of the calling process decide it: Object.Does is
// the command a refusal names. Its rule reads no actor, since the name a
// command gives is what it is there not to believe.
const ActReadMail Action = "read the mail of"

func init() { coreRules[ActReadMail] = packable(ruleReadMail) }

func ruleReadMail(ctx context.Context, tx *bolt.Tx, _ string, act Action, obj Object) error {
	reader, held, err := mailReader(tx, ctx)
	if err != nil || !held || reader == obj.Name {
		return err
	}
	ops, err := operatorsIn(tx)
	if err != nil || ops.is(reader) {
		return err
	}
	return fmt.Errorf("%s: only %s or the operator may read or acknowledge %s's mail; this is %s, whatever actor the command names",
		obj.does(act), obj.Name, obj.Name, or(reader, "a caller the yard cannot name"))
}

// mailReader is whom the records hold the caller to when it reads mail.
// held is true for an agent's pane, whose name is the session's actor or
// the crew member, and for a socket peer the OS could not identify, which
// has none. A person, an exec session's command (the operator's own
// program) and the owning process are not held: what they name stands.
func mailReader(tx *bolt.Tx, ctx context.Context) (name string, held bool, err error) {
	if unknown, _ := ctx.Value(unknownCallerKey{}).(bool); unknown {
		return "", true, nil
	}
	if callerOf(ctx) <= 0 {
		return "", false, nil
	}
	var stray string
	kind, sess, err := callerNamed(tx, ctx, &stray)
	switch {
	case err != nil:
		return "", false, err
	case kind == CallerBead && sess != nil:
		return sessionActor(sess), true, nil
	case kind == CallerBead:
		return stray, true, nil
	case kind == CallerCrew:
		r, err := paneCrew(tx, callerOf(ctx))
		if err != nil || r == nil {
			return stray, true, err
		}
		return r.Name, true, nil
	}
	return "", false, nil
}

// isDaemon reports a call over the socket from the daemon, which reads
// every inbox to nudge its owner, wherever it was started from.
func (s *Store) isDaemon(ctx context.Context) bool {
	return callerOf(ctx) > 0 && s.daemonOnly(ctx, "") == nil
}

// mayReadMail refuses a read or acknowledgement of name's mail by command to anyone ActReadMail
// refuses, and logs the refusal, so the operator sees who asked.
func (s *Store) mayReadMail(ctx context.Context, tx *bolt.Tx, kind ObjectKind, name, command string) error {
	if s.isDaemon(ctx) {
		return nil
	}
	err := s.may(ctx, tx, "", ActReadMail, Object{Kind: kind, Name: name, Does: command})
	if log := s.log.Load(); err != nil && log != nil {
		log.Warn("mail read refused", "command", command, "error", err)
	}
	return err
}

// mailShown is which events a read of the log may answer the caller: a
// mail or a reaction is shown to its two parties and the operator, and
// every other event to anyone. Such a read leaves the rest out and is not
// refused, since a bead's history and the yard's events are read from
// panes too.
func (s *Store) mailShown(ctx context.Context, tx *bolt.Tx) (func(Event) bool, error) {
	every := func(Event) bool { return true }
	if s.isDaemon(ctx) {
		return every, nil
	}
	reader, held, err := mailReader(tx, ctx)
	if err != nil || !held {
		return every, err
	}
	ops, err := operatorsIn(tx)
	if err != nil || ops.is(reader) {
		return every, err
	}
	return func(e Event) bool {
		var to string
		switch e.Kind {
		case "mail":
			to = MailReceiver(e)
		case "reaction":
			to, _ = e.Data["to"].(string)
		default:
			return true
		}
		return reader != "" && (e.Actor == reader || to == reader)
	}, nil
}

// InboxPage is the start of a crew member's unacknowledged events.
type InboxPage struct {
	Events []Event `json:"events"` // oldest first, at most the limit
	Total  int     `json:"total"`  // all unacknowledged events
	Last   uint64  `json:"last"`   // seq of the newest unacknowledged event
}

// Inbox returns up to limit unacknowledged events for the crew member. It
// reads only the crew member's own index entries and those of its --on kinds
// after its cursor, never the rest of the log.
func (s *Store) Inbox(ctx context.Context, name string, limit int) (*InboxPage, error) {
	return s.InboxFor(ctx, name, "", limit)
}

// InboxFor is Inbox for one session's slice: the line session's ("") or
// the conversation session's for user. A user with no conversation is
// refused: its mail falls back to the line slice, which reads it.
func (s *Store) InboxFor(ctx context.Context, name, user string, limit int) (*InboxPage, error) {
	page := &InboxPage{Events: []Event{}}
	err := s.read(func(tx *bolt.Tx) error {
		if err := s.mayReadMail(ctx, tx, KindCrew, name, "yardr inbox"); err != nil {
			return err
		}
		r := new(CrewMember)
		if ok, err := get(tx, bCrew, name, r); err != nil {
			return err
		} else if !ok {
			return fmt.Errorf("crew member %s: %w", name, ErrNotFound)
		}
		cursor, err := sliceCursor(r, user)
		if err != nil {
			return err
		}
		evs, err := inboxEventsBetween(tx, r, cursor, 0)
		s.inboxReads.Add(int64(len(evs)))
		if err != nil {
			return err
		}
		for _, e := range evs {
			if forSlice(r, user, e) {
				page.Total++
				page.Last = e.Seq
				if limit <= 0 || len(page.Events) < limit {
					page.Events = append(page.Events, e)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return page, nil
}

// mayReadInbox asks whether actor may read or acknowledge (does) the
// user's inbox (ActReadInbox): the user and operator may. A pane's author
// is resolved before policy; elsewhere actor is the caller's word. With
// no actor, older clients read as the user. It returns the resolved reader
// for acknowledgements, including a pane author's.
func (s *Store) mayReadInbox(ctx context.Context, tx *bolt.Tx, name, actor, does string) (string, error) {
	if err := s.mayReadMail(ctx, tx, KindUser, name, "yardr inbox"); err != nil {
		return "", err
	}
	resolved, err := paneAuthor(tx, callerOf(ctx), actor)
	if err != nil {
		return "", err
	}
	if resolved == "" {
		resolved = name
	}
	if err := s.may(ctx, tx, resolved, ActReadInbox, Object{Kind: KindUser, Name: name, Does: does}); err != nil {
		return "", err
	}
	return resolved, nil
}
