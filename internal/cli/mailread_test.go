package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"yardr.dev/yardr/internal/peer"
	"yardr.dev/yardr/internal/store"
	"yardr.dev/yardr/internal/storetest"
	"yardr.dev/yardr/internal/testload"
)

// A read of mail is the pane's, whatever actor the command names: a bead's
// agent reads its own, a crew member theirs, and a person and the daemon read
// as before. A crew member's pane acknowledges its own inbox alone, too. The yard is a throwaway one over its own socket, its people and
// agents made up, and this test process stands in for the agent's pane.
func TestMailIsReadAsThePaneNotTheNamedActor(t *testing.T) {
	t.Parallel()
	// yard is a yard with mail between its parties, none of it a pane's yet:
	// pane makes this process the pane of who.
	yard := func(t *testing.T) (st store.API, owned *store.Store, log *bytes.Buffer, pane func(handle map[string]any)) {
		t.Helper()
		api, owned := storetest.NewRPCOwned(t)
		st = userYardOn(t, api)
		// The test process holds the daemon's lock for the fixture, and the
		// daemon reads every inbox.
		owned.SetDaemonChecker(func(int) bool { return false })
		log = new(bytes.Buffer)
		owned.SetLogger(slog.New(slog.NewTextHandler(log, nil)))
		ctx := context.Background()
		mustAs(t, st, "jo", "user", "add", "ada")
		if _, err := owned.PutCrew(ctx, store.CrewMember{Name: "clerk", Runner: "herdr"}, "jo"); err != nil {
			t.Fatal(err)
		}
		for _, m := range [][3]string{
			{"yardmaster", "for the yardmaster", "jo"},
			{"clerk", "for the clerk", "jo"},
			{"ada", "for ada", "yardmaster"},
		} {
			if err := owned.Mail(ctx, m[0], m[1], m[2]); err != nil {
				t.Fatal(err)
			}
		}
		return st, owned, log, func(handle map[string]any) {
			handle["shell_pid"] = os.Getpid()
			me, err := peer.Describe(os.Getpid())
			if err != nil {
				t.Fatal(err)
			}
			handle["shell_start"] = me.Start
		}
	}
	// mails is the text of every mail a read of the log answers.
	mails := func(t *testing.T, st store.API) string {
		t.Helper()
		ctx := context.Background()
		since, err := st.EventsSince(ctx, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		recent, err := st.Events(ctx, "", 1000)
		if err != nil {
			t.Fatal(err)
		}
		kind, err := st.EventsOfKind(ctx, "mail", 100)
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal([][]store.Event{since, recent, kind})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	t.Run("a bead's agent", func(t *testing.T) {
		t.Parallel()
		st, owned, log, pane := yard(t)
		ctx := context.Background()
		// A person, who is in no pane, reads as before.
		if out := mustAs(t, st, "jo", "mail", "--with", "yardmaster"); !strings.Contains(out, "for the yardmaster") {
			t.Fatalf("the operator's mail --with:\n%s", out)
		}
		mustAs(t, st, "jo", "inbox", "--crew", "clerk")
		if err := owned.PutGroup(ctx, store.Group{Name: "hands", Runner: "herdr"}, "jo"); err != nil {
			t.Fatal(err)
		}
		b, err := owned.CreateBead(ctx, store.NewBead{Title: "a", Stage: "new"}, "jo")
		if err != nil {
			t.Fatal(err)
		}
		sess, err := owned.Claim(ctx, b.ID, "hands", "new", "yard")
		if err != nil {
			t.Fatal(err)
		}
		builder := b.ID + "-new"
		h := map[string]any{"agent": builder}
		pane(h)
		if err := owned.MarkRunning(ctx, sess.ID, h); err != nil {
			t.Fatal(err)
		}

		refusedAs(t, st, "yardmaster", "yardr mail --with: only yardmaster or the operator may read or acknowledge yardmaster's mail; this is "+builder, "mail", "--with", "ada")
		refusedAs(t, st, "jo", "yardr mail --with: only jo", "mail", "--with", "yardmaster")
		refusedAs(t, st, "yardmaster", "yardr inbox: only yardmaster", "inbox", "--crew", "yardmaster")
		refusedAs(t, st, "ada", "yardr inbox: only ada", "inbox")
		for _, want := range []string{`command="yardr mail --with"`, `command="yardr inbox"`} {
			if !strings.Contains(log.String(), "mail read refused") || !strings.Contains(log.String(), want) {
				t.Fatalf("log has no refusal with %s:\n%s", want, log)
			}
		}
		out := mustAs(t, st, "yardmaster", "crew", "show", "clerk")
		if !strings.Contains(out, "inbox not shown") {
			t.Fatalf("crew show of another's:\n%s", out)
		}
		if got := mails(t, st); strings.Contains(got, "for ") {
			t.Fatalf("the log gave another's mail:\n%s", got)
		}

		// Its own mail it reads.
		mustAs(t, st, builder, "mail", "yardmaster", "from the builder")
		if out := mustAs(t, st, builder, "mail", "--with", "yardmaster"); !strings.Contains(out, "from the builder") || strings.Contains(out, "for the yardmaster") {
			t.Fatalf("its own mail --with:\n%s", out)
		}
		if got := mails(t, st); !strings.Contains(got, "from the builder") {
			t.Fatalf("the log left its own mail out:\n%s", got)
		}

		// The stream leaves out the same, of the backlog and of what comes.
		stream, cancel := context.WithCancel(ctx)
		defer cancel()
		ch, err := st.Subscribe(stream, 0)
		if err != nil {
			t.Fatal(err)
		}
		if err := owned.Mail(ctx, "clerk", "for the clerk, later", "jo"); err != nil {
			t.Fatal(err)
		}
		if err := owned.Mail(ctx, "yardmaster", "the last one", builder); err != nil {
			t.Fatal(err)
		}
		for e := range ch {
			text, _ := e.Data["text"].(string)
			if strings.HasPrefix(text, "for ") {
				t.Fatalf("the stream gave another's mail: %q", text)
			}
			if text == "the last one" {
				break
			}
		}
	})

	t.Run("a crew member", func(t *testing.T) {
		t.Parallel()
		st, owned, _, pane := yard(t)
		h := map[string]any{}
		pane(h)
		if err := owned.CrewStarted(context.Background(), "yardmaster", h); err != nil {
			t.Fatal(err)
		}
		if out := mustAs(t, st, "yardmaster", "inbox", "--crew", "yardmaster"); !strings.Contains(out, "for the yardmaster") {
			t.Fatalf("its own inbox:\n%s", out)
		}
		if out := mustAs(t, st, "yardmaster", "mail", "--with", "ada"); !strings.Contains(out, "for ada") {
			t.Fatalf("its own mail --with:\n%s", out)
		}
		if out := mustAs(t, st, "yardmaster", "crew", "show", "yardmaster"); !strings.Contains(out, "inbox 1 unread") {
			t.Fatalf("crew show of itself:\n%s", out)
		}
		refusedAs(t, st, "clerk", "yardr inbox: only clerk or the operator may read or acknowledge clerk's mail; this is yardmaster", "inbox", "--crew", "clerk")

		// The socket takes the ack with no read before it, so it is guarded
		// on its own.
		ctx := context.Background()
		unread := func(name string) *store.InboxPage {
			t.Helper()
			page, err := owned.Inbox(ctx, name, 0)
			if err != nil {
				t.Fatal(err)
			}
			return page
		}
		theirs := unread("clerk")
		for _, ack := range []func() error{
			func() error { return st.AckInbox(ctx, "clerk", theirs.Last) },
			func() error { return st.AckInboxFor(ctx, "clerk", "", theirs.Last) },
		} {
			want := "yardr inbox --ack: only clerk or the operator may read or acknowledge clerk's mail; this is yardmaster"
			if err := ack(); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("ack of another's inbox: %v, want %q", err, want)
			}
		}
		if got := unread("clerk").Total; got != theirs.Total {
			t.Fatalf("the refused acks left clerk %d unread, want %d", got, theirs.Total)
		}
		if err := st.AckInbox(ctx, "yardmaster", unread("yardmaster").Last); err != nil {
			t.Fatal(err)
		}
		if got := unread("yardmaster").Total; got != 0 {
			t.Fatalf("its own ack left %d unread", got)
		}
	})
	// The files, reactions and prime of another's mail are kept from a pane
	// too, and leaving mail out of the log drops nothing that follows it.
	t.Run("what else a pane is kept from", func(t *testing.T) {
		t.Parallel()
		st, owned, _, pane := yard(t)
		ctx := context.Background()
		blob, err := owned.PutBlob(ctx, []byte("the clerk's file"))
		if err != nil {
			t.Fatal(err)
		}
		if err := owned.Mail(ctx, "clerk", "for the clerk, a file", "ada", store.BlobFile{Hash: blob.Hash, Name: "a.txt"}); err != nil {
			t.Fatal(err)
		}
		head, err := owned.Head(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err := owned.React(ctx, head, "👍", "ada"); err != nil {
			t.Fatal(err)
		}
		// More hidden mail than the stream reads of its backlog at a time.
		for range 1100 {
			if err := owned.Mail(ctx, "clerk", "for the clerk, again", "jo"); err != nil {
				t.Fatal(err)
			}
		}
		if err := owned.Mail(ctx, "yardmaster", "the last one", "jo"); err != nil {
			t.Fatal(err)
		}
		h := map[string]any{}
		pane(h)
		if err := owned.CrewStarted(ctx, "yardmaster", h); err != nil {
			t.Fatal(err)
		}

		if _, err := st.MailBlob(ctx, "clerk", blob.Hash); err == nil || !strings.Contains(err.Error(), "only clerk or the operator") {
			t.Fatalf("another's file: %v", err)
		}
		if _, err := st.CrewPrime(ctx, "clerk"); err == nil || !strings.Contains(err.Error(), "only clerk or the operator") {
			t.Fatalf("another's prime: %v", err)
		}
		// A caller the system cannot identify is nobody, so it reads no mail.
		if _, _, err := owned.Conversation(store.WithUnknownCaller(ctx), "clerk", "jo", 0, 0, 0); err == nil || !strings.Contains(err.Error(), "a caller the yard cannot name") {
			t.Fatalf("an unknown caller's read: %v", err)
		}
		if _, err := st.CrewPrime(ctx, "yardmaster"); err != nil {
			t.Fatalf("its own prime: %v", err)
		}
		reactions, err := st.EventsOfKind(ctx, "reaction", 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(reactions) != 0 {
			t.Fatalf("the log gave another's reaction: %v", reactions)
		}

		stream, cancel := context.WithCancel(ctx)
		defer cancel()
		ch, err := st.Subscribe(stream, 0)
		if err != nil {
			t.Fatal(err)
		}
		deadline := time.After(testload.Scale(30 * time.Second))
		for {
			select {
			case e, ok := <-ch:
				if !ok {
					t.Fatal("the stream ended before the mail after the hidden ones")
				}
				text, _ := e.Data["text"].(string)
				if strings.HasPrefix(text, "for the clerk") {
					t.Fatalf("the stream gave another's mail: %q", text)
				}
				if text == "the last one" {
					return
				}
			case <-deadline:
				t.Fatal("the stream never reached the mail after the hidden ones")
			}
		}
	})
}
