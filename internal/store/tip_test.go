package store_test

import (
	"context"
	"testing"

	"yardr.dev/yardr/internal/store"
	"yardr.dev/yardr/internal/storetest"
)

// beadTip is the bead's metadata tip, nil where it has none.
func beadTip(t *testing.T, s store.API, id string) any {
	t.Helper()
	b, err := s.GetBead(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return b.Metadata["tip"]
}

// depotPath is where the depot name's checkout is.
func depotPath(t *testing.T, s store.API, name string) string {
	t.Helper()
	d, err := s.GetDepot(context.Background(), name)
	if err != nil {
		t.Fatal(err)
	}
	return d.Path
}

// moveTo commits on the bead id's branch in repo, creating the branch where it
// is not there, and returns the commit.
func moveTo(t *testing.T, repo, id string) string {
	t.Helper()
	c := runGit(t, repo, "commit-tree", "-p", "main", "-m", "work on "+id, "main^{tree}")
	runGit(t, repo, "branch", "-f", store.Branch(id), c)
	return c
}

// A done keeps the commit the bead's branch is at as the bead's tip, which
// the assembly holds the landing to (contrib/assembly/merge-local), in the
// move's own write, whoever reports it: each verdict in turn, so the key is
// what the last one saw. A done that finds no branch, or cannot read it,
// keeps none, so that only a bead reported done before tips were kept has no
// key. A depot with no checkout keeps none too, and a directory depot, which
// has no branches, no key.
func TestDoneKeepsTheBranchTip(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, map[string]string{"README": "x\n"})
	s := storetest.New(t)
	ctx := context.Background()
	f, err := store.ParseFlow("new -> review on done\nreview -> security on done\nsecurity -> approved on done\napproved -> merged\nmerged terminal\n")
	if err != nil {
		t.Fatal(err)
	}
	f.Name = "pipe"
	if _, err := s.PutFlow(ctx, *f, "me"); err != nil {
		t.Fatal(err)
	}
	for _, d := range []store.Depot{
		{Name: "yard", Path: repo, Base: "main"},
		{Name: "gone", Path: t.TempDir(), Base: "main"}, // no repository there
		{Name: "bare", Base: "main"},                    // no checkout at all
		{Name: "files", Path: t.TempDir(), Kind: store.DepotDir},
	} {
		if err := s.PutDepot(ctx, d, "me"); err != nil {
			t.Fatal(err)
		}
		if err := s.SetFlowPointer(ctx, d.Name, "", "pipe", "me"); err != nil {
			t.Fatal(err)
		}
	}
	for id, depot := range map[string]string{"yd-1": "yard", "yd-2": "yard", "yd-3": "gone", "yd-4": "bare", "yd-5": "files"} {
		if _, err := s.CreateBead(ctx, store.NewBead{ID: id, Title: id, Depot: depot, Stage: "new"}, "me"); err != nil {
			t.Fatal(err)
		}
	}
	done := func(id string, exp store.Expect) {
		t.Helper()
		if _, err := s.Done(ctx, id, "done", "", exp, "me"); err != nil {
			t.Fatalf("done %s: %v", id, err)
		}
	}

	built := moveTo(t, repo, "yd-1")
	done("yd-1", store.Expect{})
	if got := beadTip(t, s, "yd-1"); got != built {
		t.Fatalf("the builder's done kept tip %v, want %s", got, built)
	}
	evs, err := s.Events(ctx, "yd-1", 50)
	if err != nil {
		t.Fatal(err)
	}
	if e := evs[len(evs)-1]; e.Kind != "advanced" || e.Data["tip"] != built {
		t.Fatalf("the done's event = %+v, want advanced with tip %s", e, built)
	}
	// The reviewer commits a fix and names the revision it read, which the
	// tip, written in the same write, does not turn stale.
	reviewed := moveTo(t, repo, "yd-1")
	b, err := s.GetBead(ctx, "yd-1")
	if err != nil {
		t.Fatal(err)
	}
	done("yd-1", store.Expect{Revision: b.Revision})
	if got := beadTip(t, s, "yd-1"); got != reviewed {
		t.Fatalf("the reviewer's done kept tip %v, want %s", got, reviewed)
	}
	// An advance is no verdict, and keeps the tip as it is.
	moveTo(t, repo, "yd-1")
	if _, err := s.Advance(ctx, "yd-1", "approved", store.Expect{}, "me"); err != nil {
		t.Fatal(err)
	}
	if got := beadTip(t, s, "yd-1"); got != reviewed {
		t.Fatalf("an advance left tip %v, want %s", got, reviewed)
	}

	// The word is the one the assembly reads (contrib/assembly/merge-local).
	for id, want := range map[string]any{"yd-2": "none", "yd-3": "none", "yd-4": nil, "yd-5": nil} {
		done(id, store.Expect{})
		if got := beadTip(t, s, id); got != want {
			t.Errorf("bead %s kept tip %v, want %v", id, got, want)
		}
	}
	if got, err := s.GetBead(ctx, "yd-3"); err != nil || got.Stage != "review" {
		t.Fatalf("bead = %+v, %v, want the done whose branch could not be read to stand", got, err)
	}
}

// A device's or a client's own MoveBead of a done outcome keeps the tip as
// Done does: it is Done's move.
func TestMoveBeadKeepsTheBranchTip(t *testing.T) {
	t.Parallel()
	y := stageMovesYard(t, nil, map[string][]string{"critique": {"ada"}})
	b, err := y.api.CreateBead(y.ctx, store.NewBead{Title: "a design", Depot: "web", Stage: "critique"}, "me")
	if err != nil {
		t.Fatal(err)
	}
	built := moveTo(t, y.repo, b.ID)
	if _, err := y.api.MoveBead(y.ctx, b.ID, "done", "", "", waitingRevision(t, y.api, y.ctx, b.ID, "ada"), "ada"); err != nil {
		t.Fatal(err)
	}
	if got := beadTip(t, y.api, b.ID); got != built || y.stage(t, b.ID) != "decide" {
		t.Fatalf("the moved bead is in %s with tip %v, want decide with %s", y.stage(t, b.ID), got, built)
	}
}

// A bead that came from a peer may be worked on the sender's branch alone,
// while its own stays at the base: the done keeps that branch's commit from
// the overflow remote, or none, never the base. The bead's own branch counts
// once it holds work.
func TestDoneOfAPeerBeadKeepsNoBaseTip(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, map[string]string{"README": "x\n"})
	base := runGit(t, repo, "rev-parse", "main")
	y := newBeadYard(t)
	if err := y.api.PutDepot(y.ctx, store.Depot{Name: "web", Path: repo, Base: "main"}, "jo"); err != nil {
		t.Fatal(err)
	}
	putNamed(t, y.api, "rounds", "arrived -> build on done | returned on refused\nbuild -> arrived on done\nreturned terminal\n")
	if _, err := y.api.SetPeerIntake(y.ctx, "north", &store.PeerIntake{Depot: "web", Flow: "rounds"}, "jo"); err != nil {
		t.Fatal(err)
	}
	y.take(t, beadMsg("b1", "web-k3f9", nil))
	id := y.arrived(t).ID
	done := func(want, when string) {
		t.Helper()
		if _, err := y.api.Done(y.ctx, id, "done", "", store.Expect{}, "jo"); err != nil {
			t.Fatalf("done %s: %v", when, err)
		}
		if got := beadTip(t, y.api, id); got != want {
			t.Errorf("%s: tip %v, want %s (base %s)", when, got, want, base)
		}
	}

	done("none", "with no branch")
	runGit(t, repo, "branch", store.Branch(id), base)
	done("none", "with the bead's branch at the base")
	runGit(t, repo, "update-ref", "refs/remotes/overflow/yard/web-k3f9", base)
	done("none", "with the sender's branch at the base too")
	theirs := runGit(t, repo, "commit-tree", "-p", "main", "-m", "work", "main^{tree}")
	runGit(t, repo, "update-ref", "refs/remotes/overflow/yard/web-k3f9", theirs)
	done(theirs, "with the work on the sender's branch")
	done(moveTo(t, repo, id), "with work on the bead's own branch")
}

// A peer bead's branch holds no work where it stands at either base: the
// commit the sender named, or the depot's own base, which has moved since.
func TestDoneOfAPeerBeadSkipsBothBases(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, map[string]string{"README": "x\n"})
	sent := runGit(t, repo, "commit-tree", "-p", "main", "-m", "the sender's base", "main^{tree}")
	runGit(t, repo, "remote", "add", "origin", "https://example.net/web.git")
	runGit(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	y := newBeadYard(t)
	if err := y.api.PutDepot(y.ctx, store.Depot{Name: "web", Path: repo, Base: "origin/main"}, "jo"); err != nil {
		t.Fatal(err)
	}
	putNamed(t, y.api, "rounds", "arrived -> build on done | returned on refused\nbuild -> arrived on done\nreturned terminal\n")
	if _, err := y.api.SetPeerIntake(y.ctx, "north", &store.PeerIntake{Depot: "web", Flow: "rounds"}, "jo"); err != nil {
		t.Fatal(err)
	}
	y.take(t, beadMsg("b1", "web-k3f9", func(b map[string]any) {
		b["git"] = map[string]any{"base": "main", "base_commit": sent, "remote": "https://example.net/web.git"}
	}))
	id := y.arrived(t).ID
	runGit(t, repo, "update-ref", "refs/remotes/origin/main", runGit(t, repo, "commit-tree", "-p", "main", "-m", "moved on", "main^{tree}"))
	for _, c := range []struct{ at, when string }{{sent, "at the sender's base"}, {"origin/main", "at the depot's base"}} {
		runGit(t, repo, "branch", "-f", store.Branch(id), c.at)
		if _, err := y.api.Done(y.ctx, id, "done", "", store.Expect{}, "jo"); err != nil {
			t.Fatalf("done %s: %v", c.when, err)
		}
		if got := beadTip(t, y.api, id); got != "none" {
			t.Errorf("%s: tip %v, want none", c.when, got)
		}
	}
}
