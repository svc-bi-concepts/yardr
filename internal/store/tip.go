package store

import (
	"context"
	"errors"
	"strings"
)

// noTip is the tip a done keeps where it read no commit: the key then says
// the yard looked, which an absent key does not, and the assembly lands no
// commit made after it.
const noTip = "none"

// branchTip is the commit bead id's branch is at in its git depot's checkout,
// which every move that reports a done outcome keeps as the bead's metadata
// tip (withTip): the assembly lands no other (contrib/assembly/merge-local),
// so that what runs on after a verdict, an agent finishing its turn or a
// command it left running, cannot add a commit nobody reviewed. It is noTip
// where there is no such branch or it cannot be read, the latter logged, and
// "" for a bead in no git depot's checkout, which keeps none. A bead that came
// from a peer is read by peerTip. It runs git, so it is read before the move's
// write.
func (s *Store) branchTip(ctx context.Context, id string) string {
	b, err := s.GetBead(ctx, id)
	if err != nil || b.Depot == nil {
		return "" // a bead that is not there is the move's to refuse
	}
	d, err := s.GetDepot(ctx, *b.Depot)
	if err == nil && (d.IsDir() || d.Path == "") { // git -C "" would read the yard's own directory
		return ""
	}
	var out []byte
	switch {
	case err != nil:
	case b.Peer != nil && b.Peer.Direction == "in":
		out, err = s.peerTip(ctx, *d, b)
	default:
		out, err = git(ctx, d.Path, "rev-parse", "--verify", "--quiet", "refs/heads/"+Branch(b.ID))
	}
	if log := s.log.Load(); err != nil && !errors.Is(err, errGitNotFound) && log != nil {
		log.Warn("the tip of a bead's branch was not read", "bead", b.ID, "err", err)
	}
	if err != nil {
		return noTip
	}
	return strings.TrimSpace(string(out))
}

// overflowRemote is the remote a depot shares with the yard that sends it
// beads, where the work on one is pushed as the branch of the sender's id.
const overflowRemote = "overflow"

// peerTip is branchTip's commit for b, a bead that came from a peer. Its work
// may be on the sender's branch alone: a reviewer reads that one, while the
// bead's own branch stays where its session made it, at the base, which a
// reader of the tip would ship in place of the work. So the bead's own branch
// counts only where it holds a commit the base does not, the sender's branch
// on overflowRemote is read next under the same rule, and errGitNotFound says
// neither does.
func (s *Store) peerTip(ctx context.Context, d Depot, b *Bead) ([]byte, error) {
	family, err := s.Family(ctx, b.ID)
	if err != nil {
		return nil, err
	}
	refs := []string{"refs/heads/" + Branch(b.ID)}
	// The sender's id is the peer's text, which rev-parse would otherwise
	// read as any revision.
	if theirs := Branch(b.Peer.Bead); IsBeadBranch(theirs) {
		refs = append(refs, "refs/remotes/"+overflowRemote+"/"+theirs)
	}
	for _, ref := range refs {
		commit, err := git(ctx, d.Path, "rev-parse", "--verify", "--quiet", ref)
		if errors.Is(err, errGitNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		// Both bases: the branch is made from the commit the sender named,
		// or from the depot's base where it named none.
		own, err := git(ctx, d.Path, "rev-list", "--max-count=1", strings.TrimSpace(string(commit)), "--not", family.Base, d.Base)
		if err != nil {
			return nil, err
		}
		if len(own) > 0 {
			return commit, nil
		}
	}
	return nil, errGitNotFound
}

// withTip is pick, a done's, keeping tip as the bead's metadata and on the
// move's event, in the move's own write; "" keeps nothing.
func withTip(pick func(f *Flow, b *beadRow, data map[string]any) (string, error), tip string) func(f *Flow, b *beadRow, data map[string]any) (string, error) {
	return func(f *Flow, b *beadRow, data map[string]any) (string, error) {
		to, err := pick(f, b, data)
		if err != nil || tip == "" {
			return to, err
		}
		if b.Metadata == nil {
			b.Metadata = map[string]any{}
		}
		b.Metadata["tip"], data["tip"] = tip, tip
		return to, nil
	}
}
