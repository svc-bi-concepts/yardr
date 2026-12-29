package store

import (
	"slices"
	"strings"
	"testing"
)

// mailYard is runYard with a second peer, south, and both links as made
// before new links were stored with a limit.
func mailYard(t *testing.T) *askYard {
	t.Helper()
	y, _ := runYard(t)
	if _, err := y.AddPeer(y.ctx, Peer{Name: "south", Key: Public(newKey(t))}, "mckean"); err != nil {
		t.Fatal(err)
	}
	oldLink(t, y.Store, "south")
	return y
}

func mailLimits(t *testing.T, y *askYard) []int {
	t.Helper()
	return []int{y.peerOf(t, "airy").MailsAnHour(), y.peerOf(t, "south").MailsAnHour()}
}

// A link made now takes NewPeerMailLimit; one stored with no number keeps
// PeerMailLimit, and a lower number the operator chose stays.
func TestNewPeerTakesTheHighMailLimit(t *testing.T) {
	t.Parallel()
	y, _ := runYard(t)
	p, err := y.AddPeer(y.ctx, Peer{Name: "south", Key: Public(newKey(t))}, "mckean")
	if err != nil || p.MailsAnHour() != NewPeerMailLimit || NewPeerMailLimit != 10000 {
		t.Fatalf("a new link = %+v, %v; want %d mails", p, err, NewPeerMailLimit)
	}
	if p, err = y.PairPeer(y.ctx, Peer{Name: "west", Key: Public(newKey(t))}, "mckean"); err != nil || p.MailsAnHour() != NewPeerMailLimit {
		t.Fatalf("a paired link = %+v, %v; want %d mails", p, err, NewPeerMailLimit)
	}
	if got := y.peerOf(t, "airy").MailsAnHour(); got != PeerMailLimit {
		t.Fatalf("a link stored with no number takes %d, want %d", got, PeerMailLimit)
	}
	for _, n := range []int{100, PeerMailLimit} {
		if p, err = y.AllowPeer(y.ctx, "south", PeerAllow{MailLimit: n}, "yardmaster"); err != nil || p.MailsAnHour() != n {
			t.Fatalf("lowered to %d = %+v, %v", n, p, err)
		}
	}
}

// Several links change in one write or none, and only the operator raises.
func TestSetPeerMailLimitsIsAllOrNone(t *testing.T) {
	t.Parallel()
	y := mailYard(t)
	for name, c := range map[string]struct {
		ch    PeerMailLimits
		actor string
		want  string
	}{
		"an unknown peer":   {PeerMailLimits{Peers: map[string]int{"airy": 100, "nowhere": 100}}, "mckean", "peer nowhere"},
		"a number too high": {PeerMailLimits{Peers: map[string]int{"airy": 100, "south": 10001}}, "mckean", "not 10001"},
		"no number":         {PeerMailLimits{All: true}, "mckean", "not 0"},
		"all and a name":    {PeerMailLimits{All: true, Limit: 100, Peers: map[string]int{"airy": 1}}, "mckean", "not both"},
		"no operator":       {PeerMailLimits{All: true, Limit: 100}, "yardmaster", "operator"},
	} {
		if _, err := y.SetPeerMailLimits(y.ctx, c.ch, c.actor); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q in it", name, err, c.want)
		}
		if got := mailLimits(t, y); !slices.Equal(got, []int{30, 30}) {
			t.Fatalf("%s: the limits are %v after the refusal", name, got)
		}
	}
	changes, err := y.SetPeerMailLimits(y.ctx, PeerMailLimits{All: true, Limit: 10000}, "mckean")
	want := []PeerMailChange{{"airy", 30, 10000}, {"south", 30, 10000}}
	if err != nil || !slices.Equal(changes, want) {
		t.Fatalf("all peers = %+v, %v; want %+v", changes, err, want)
	}
	back := PeerMailBack(changes)
	if back != "yardr peer mail-limit airy=30 south=30" {
		t.Fatalf("the command that takes it back = %q", back)
	}
	// Taking less is anyone's, so the yardmaster may put them back.
	ch, err := ParsePeerMailLimits(strings.Fields(back)[3:], false, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := y.SetPeerMailLimits(y.ctx, ch, "yardmaster"); err != nil {
		t.Fatal(err)
	}
	if got := mailLimits(t, y); !slices.Equal(got, []int{30, 30}) {
		t.Fatalf("put back, the limits are %v", got)
	}
}

// One card names every link before and after, weighs nothing, and its
// approval makes all the changes; a peer's own reach approves none.
func TestRunAskPeerMailLimit(t *testing.T) {
	t.Parallel()
	for _, run := range []string{"peer mail-limit south airy --limit 10000", "peer mail-limit --all --limit 10000"} {
		y := mailYard(t)
		seq := y.ask(t, runAsk(run), "yardmaster")
		ask := y.asked(t, seq).Ask
		if len(ask.Weight) != 0 {
			t.Fatalf("%s weighs %v", run, ask.Weight)
		}
		does := strings.Join(ask.Run.Does, "\n")
		for _, want := range []string{"the link with airy (", "the link with south (", "takes 10000 mails and asks an hour from it. It takes 30 now."} {
			if !strings.Contains(does, want) {
				t.Fatalf("%s: the card lacks %q:\n%s", run, want, does)
			}
		}
		if ask.Run.Back != "yardr peer mail-limit airy=30 south=30" {
			t.Fatalf("%s: back = %q", run, ask.Run.Back)
		}
		for _, peer := range []string{"airy", "south"} {
			if _, err := y.ApproveAsk(WithReach(y.ctx, peer), y.bead, seq, "mckean", false, nil, 0); err == nil || !strings.Contains(err.Error(), "widen its own link") {
				t.Fatalf("%s: approved through %s's reach: %v", run, peer, err)
			}
		}
		if _, err := y.ApproveAsk(y.ctx, y.bead, seq, "yardmaster", false, nil, 0); err == nil {
			t.Fatalf("%s: a crew member approved it", run)
		}
		if _, err := y.ApproveAsk(y.ctx, y.bead, seq, "mckean", false, nil, 0); err != nil {
			t.Fatalf("%s: %v", run, err)
		}
		if got := mailLimits(t, y); !slices.Equal(got, []int{10000, 10000}) {
			t.Fatalf("%s: the limits are %v", run, got)
		}
	}
}

// A card is approved only for the links it named at the numbers it named,
// and a command that raises none, or mixes in another change, is no card.
func TestRunAskPeerMailLimitRefusals(t *testing.T) {
	t.Parallel()
	y := mailYard(t)
	seq := y.ask(t, runAsk("peer mail-limit --all --limit 500"), "yardmaster")
	if _, err := y.SetPeerMailLimits(y.ctx, PeerMailLimits{Peers: map[string]int{"south": 500}}, "mckean"); err != nil {
		t.Fatal(err)
	}
	if _, err := y.ApproveAsk(y.ctx, y.bead, seq, "mckean", false, nil, 0); err == nil || !strings.Contains(err.Error(), "from before that changed") {
		t.Fatalf("approving a card whose link changed = %v", err)
	}
	if got := mailLimits(t, y); !slices.Equal(got, []int{30, 500}) {
		t.Fatalf("after the refusal the limits are %v", got)
	}
	// A link removed since is named as a changed card, not as one made again.
	seq = y.ask(t, runAsk("peer mail-limit --all --limit 600"), "yardmaster")
	if err := y.DeletePeer(y.ctx, "south", "mckean"); err != nil {
		t.Fatal(err)
	}
	_, err := y.ApproveAsk(y.ctx, y.bead, seq, "mckean", false, nil, 0)
	if err == nil || !strings.Contains(err.Error(), "from before that changed") || strings.Contains(err.Error(), "made again") {
		t.Fatalf("approving a card whose link was removed = %v", err)
	}
	if _, err := y.AddPeer(y.ctx, Peer{Name: "south", Key: Public(newKey(t))}, "mckean"); err != nil {
		t.Fatal(err)
	}
	y.refusedOpen(t, y.ctx, seq, "made again")
	for run, want := range map[string]string{
		"peer mail-limit airy --limit 10":                 "needs no approval",
		"peer mail-limit airy nowhere --limit 100":        "peer nowhere",
		"peer mail-limit airy --limit 100 --receive ping": "no part of this card",
		"peer mail-limit airy=100 --limit 100":            "names alone",
		"peer mail-limit airy airy --limit 100":           "named twice",
		"peer mail-limit --all airy --limit 100":          "--all names every peer",
		"peer mail-limit airy --limit 10001":              "not 10001",
	} {
		if _, err := y.AddAsk(y.ctx, y.bead, runAsk(run), "yardmaster"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q in it", run, err, want)
		}
	}
}
