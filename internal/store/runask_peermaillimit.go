// The peer mail-limit row of the run-ask list (runList): how much mail
// several links take in an hour, set in one write, so that a yard with many
// peers is one card and one approval. A limit changes how often a peer that
// is linked already is heard and nothing of who is heard or what they may
// send, so the card is routine (no weigh): the approval is the operator's
// all the same, and peer allow's kinds and grants are no part of the row.
package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// PeerMailLimits says which links take how much mail in an hour from now
// on: every link of the yard at Limit (All), or each peer of Peers at its
// own number, which is how a change is taken back.
type PeerMailLimits struct {
	All   bool           `json:"all,omitempty"`
	Limit int            `json:"limit,omitempty"`
	Peers map[string]int `json:"peers,omitempty"`
}

// PeerMailChange is one link's limit before and after. Was equals Now on a
// link that was at its number already, which nothing is written for.
type PeerMailChange struct {
	Peer string `json:"peer"`
	Was  int    `json:"was"`
	Now  int    `json:"now"`
}

const peerMailLimitUse = "yardr peer mail-limit <peer>=<n>... | <peer>... --limit <n> | --all --limit <n>"

// everyPeer stands in a row's link for all peers there are: the list is
// read from the command's words alone, which do not name them.
const everyPeer = "*"

// ParsePeerMailLimits reads the words of peer mail-limit: peers each with
// their number, or peers (or all) at the one number of limit, 0 where none
// was given.
func ParsePeerMailLimits(args []string, all bool, limit int) (PeerMailLimits, error) {
	ch := PeerMailLimits{All: all}
	bad := func(why string, a ...any) (PeerMailLimits, error) {
		return PeerMailLimits{}, fmt.Errorf("%s: "+why, append([]any{peerMailLimitUse}, a...)...)
	}
	if all {
		if len(args) > 0 {
			return bad("--all names every peer, so it takes no %s", strings.Join(args, " "))
		}
		ch.Limit = limit
		return ch, ch.check()
	}
	if len(args) == 0 {
		return bad("it names no peer")
	}
	ch.Peers = map[string]int{}
	for _, arg := range args {
		name, value, own := strings.Cut(arg, "=")
		n := limit
		switch {
		case own && limit != 0:
			return bad("%s has its own number, so --limit goes with names alone", arg)
		case own:
			var err error
			if n, err = strconv.Atoi(value); err != nil {
				return bad("%q is no number", value)
			}
		case limit == 0:
			return bad("say how much: %s=<n>, or --limit <n>", name)
		}
		if _, twice := ch.Peers[name]; twice {
			return bad("%s is named twice", name)
		}
		ch.Peers[name] = n
	}
	return ch, ch.check()
}

// check refuses a number no link takes, before anything is read.
func (ch PeerMailLimits) check() error {
	bounds := func(name string, n int) error {
		if n < 1 || n > MaxPeerMailLimit {
			return fmt.Errorf("%s: a link takes 1 to %d mails an hour, not %d", name, MaxPeerMailLimit, n)
		}
		return nil
	}
	if ch.All {
		if len(ch.Peers) > 0 {
			return errors.New("peer mail-limit: all peers, or named ones, not both")
		}
		return bounds("every peer", ch.Limit)
	}
	if len(ch.Peers) == 0 {
		return errors.New("peer mail-limit: it names no peer")
	}
	for _, name := range slices.Sorted(maps.Keys(ch.Peers)) {
		if err := bounds("peer "+name, ch.Peers[name]); err != nil {
			return err
		}
	}
	return nil
}

// words are ch as the stored command holds it.
func (ch PeerMailLimits) words() []string {
	if ch.All {
		return []string{"--all", "--limit", strconv.Itoa(ch.Limit)}
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(ch.Peers)) {
		out = append(out, name+"="+strconv.Itoa(ch.Peers[name]))
	}
	return out
}

func parsePeerMailLimit(rest []string) ([]string, error) {
	args, values, err := runWords(peerMailLimitUse, "peer mail-limit", rest, map[string]bool{"--all": false, "--limit": true})
	if err != nil {
		return nil, err
	}
	limit := 0
	switch vs := values["--limit"]; {
	case len(vs) > 1:
		return nil, fmt.Errorf("%s: --limit once", peerMailLimitUse)
	case len(vs) == 1:
		if limit, err = strconv.Atoi(vs[0]); err != nil || limit == 0 {
			return nil, fmt.Errorf("%s: --limit is a number from 1 to %d, not %q", peerMailLimitUse, MaxPeerMailLimit, vs[0])
		}
	}
	ch, err := ParsePeerMailLimits(args, len(values["--all"]) > 0, limit)
	if err != nil {
		return nil, err
	}
	return ch.words(), nil
}

// peerMailLimitsOf reads a stored peer mail-limit, which the parse above
// wrote; one it did not write names no peer and is refused by check.
func peerMailLimitsOf(argv []string) PeerMailLimits {
	words := argv[2:]
	if len(words) == 3 && words[0] == "--all" {
		n, _ := strconv.Atoi(words[2])
		return PeerMailLimits{All: true, Limit: n}
	}
	ch := PeerMailLimits{Peers: map[string]int{}}
	for _, w := range words {
		name, value, _ := strings.Cut(w, "=")
		ch.Peers[name], _ = strconv.Atoi(value)
	}
	return ch
}

func peerMailLimitLink(argv []string) ([]string, string) {
	const rule = "widen its own link"
	ch := peerMailLimitsOf(argv)
	if ch.All {
		return []string{everyPeer}, rule
	}
	return slices.Sorted(maps.Keys(ch.Peers)), rule
}

// mailChanges is each link ch is about with its limit before and after,
// sorted by name. An unknown peer refuses the whole of it.
func (w *wtx) mailChanges(ch PeerMailLimits) ([]PeerMailChange, []*Peer, error) {
	if err := ch.check(); err != nil {
		return nil, nil, err
	}
	names := slices.Sorted(maps.Keys(ch.Peers))
	if ch.All {
		if err := each(w.Tx, bPeers, "", func(k []byte, p *Peer) error {
			names = append(names, p.Name)
			return nil
		}); err != nil {
			return nil, nil, err
		}
		if len(names) == 0 {
			return nil, nil, fmt.Errorf("peer mail-limit: this yard has no peer: %w", ErrNotFound)
		}
	}
	var out []PeerMailChange
	var peers []*Peer
	for _, name := range names {
		p, err := loadPeer(w.Tx, name)
		if err != nil {
			return nil, nil, err
		}
		want := ch.Limit
		if !ch.All {
			want = ch.Peers[name]
		}
		out = append(out, PeerMailChange{Peer: name, Was: p.MailsAnHour(), Now: want})
		peers = append(peers, p)
	}
	return out, peers, nil
}

// setPeerMailLimits makes every change of ch through allowPeer, so each
// link has the check, the event and the fresh count peer allow gives it.
// The write is one: a link refused leaves every other as it was.
func (w *wtx) setPeerMailLimits(ctx context.Context, ch PeerMailLimits, actor string, by *approvedOn) ([]PeerMailChange, error) {
	changes, _, err := w.mailChanges(ch)
	if err != nil {
		return nil, err
	}
	for _, c := range changes {
		if c.Was == c.Now {
			continue
		}
		if _, err := w.allowPeer(ctx, c.Peer, PeerAllow{MailLimit: c.Now}, actor, by); err != nil {
			return nil, err
		}
	}
	return changes, nil
}

// SetPeerMailLimits sets how much mail several links take in an hour, all
// or none. To take more than a link does is the operator's, to take less is
// anyone's (AllowPeer).
func (s *Store) SetPeerMailLimits(ctx context.Context, ch PeerMailLimits, actor string) ([]PeerMailChange, error) {
	var out []PeerMailChange
	err := s.write(func(w *wtx) (err error) {
		out, err = w.setPeerMailLimits(ctx, ch, actor, nil)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// PeerMailBack is the command that puts every changed link back to the
// number it had, "" where nothing changed.
func PeerMailBack(changes []PeerMailChange) string {
	back := []string{"peer", "mail-limit"}
	for _, c := range changes {
		if c.Was != c.Now {
			back = append(back, c.Peer+"="+strconv.Itoa(c.Was))
		}
	}
	if len(back) == 2 {
		return ""
	}
	return runCommandLine(back)
}

// PeerMailSays is what was changed, one line a link, as the command prints
// it and an approval records it.
func PeerMailSays(changes []PeerMailChange) []string {
	var out []string
	for _, c := range changes {
		if c.Was == c.Now {
			out = append(out, fmt.Sprintf("peer %s: takes %d mails and asks an hour already", c.Peer, c.Now))
			continue
		}
		out = append(out, fmt.Sprintf("peer %s: takes %d mails and asks an hour, %d before", c.Peer, c.Now, c.Was))
	}
	return out
}

// checkPeerMailLimit is the command's own check as the asker: nil, which
// says it needs no approval, where no link would take more.
func checkPeerMailLimit(ctx context.Context, w *wtx, argv []string, actor string) error {
	changes, _, err := w.mailChanges(peerMailLimitsOf(argv))
	if err != nil {
		return err
	}
	for _, c := range changes {
		if c.Now > c.Was {
			if _, err := w.checkAllowPeer(ctx, c.Peer, peerAllowPermission{mailLimit: c.Now}, actor); err != nil {
				return err
			}
		}
	}
	return nil
}

// peerMailLimitCard names every link that changes with its number before
// and after, and those the command leaves as they are. The command that
// takes it back holds the old numbers, so it is the record of what stood.
// The approval is held to each link's key.
func (w *wtx) peerMailLimitCard(argv []string, _ bool) (AskRun, error) {
	changes, peers, err := w.mailChanges(peerMailLimitsOf(argv))
	if err != nil {
		return AskRun{}, err
	}
	run := AskRun{Argv: argv, Back: PeerMailBack(changes), Seen: map[string]string{}}
	var same []string
	for i, c := range changes {
		run.Seen["peer "+c.Peer] = peers[i].Key
		if c.Was == c.Now {
			same = append(same, c.Peer)
			continue
		}
		if c.Now < c.Was {
			run.BackBy = "only the operator"
		}
		run.Does = append(run.Does, fmt.Sprintf("the link with %s (%s) takes %d mails and asks an hour from it. It takes %d now.", c.Peer, peerAs(peers[i]), c.Now, c.Was))
	}
	if len(same) > 0 {
		run.Does = append(run.Does, fmt.Sprintf("Unchanged, at that number already: %s.", andList(same)))
	}
	return run, nil
}

// peerMailLimitStale refuses an approval of a card that is not the one the
// yard would write now: a link removed, added, made again or changed.
func (w *wtx) peerMailLimitStale(seq uint64, was, now AskRun) error {
	for _, seen := range slices.Sorted(maps.Keys(was.Seen)) {
		// A link that is only gone, which an --all card can outlive, was
		// not made again: what the card says of it says so.
		if now.Seen[seen] == "" {
			continue
		}
		if err := w.peerKeyStale(seq, strings.TrimPrefix(seen, "peer "), was, now); err != nil {
			return err
		}
	}
	return staleCard(seq, was, now)
}

func runPeerMailLimit(ctx context.Context, w *wtx, argv []string, actor string, by *approvedOn) (string, error) {
	changes, err := w.setPeerMailLimits(ctx, peerMailLimitsOf(argv), actor, by)
	if err != nil {
		return "", err
	}
	return strings.Join(PeerMailSays(changes), "\n"), nil
}

// mailLimitReached reports whether a command about peers is about the one
// the approval came through (runCommand.link).
func mailLimitReached(peers []string, reach string) bool {
	return reach != "" && (slices.Contains(peers, reach) || slices.Contains(peers, everyPeer))
}
