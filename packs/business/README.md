# yardr business line

The line yardr ships for a routine piece of business work, such as a report:
one agent makes it, a second one counts it again from the data, the
yardmaster decides where that is needed and files the result. It is for a
directory depot ([docs/dir-depots.md](../../docs/dir-depots.md)): nothing is
committed and nothing merges. The line says nothing of what is made; each
bead does.

    intake -> work -> check -> file -> done
                 \      |
                  `-> decide        (changes: back to work twice, then decide)

`intake`, `decide` and `file` are the yardmaster's, moved by hand, and none of
them puts a card in front of a person:

- `intake` waits in the people group `backlog`, which is the yard's: where it
  has one it is taken as it stands, else the apply makes it. Where it has
  members, the yardmaster must be one of them to move a bead on.
- `decide` and `file` wait in the people group `desk`, whose only member is to
  be the yardmaster. A bead there is a move card for the yardmaster and for no
  person. A `desk` with no members would give anyone that card, and one with
  persons in it would give it to them.

Only a member of `desk` moves a bead on from there, the operator included. An
operator at a terminal can do it in the yardmaster's name, which is then the
name the log keeps, or can close the bead:

    yardr bead advance <id> --to <stage> --actor <yardmaster>

## Applying it

The line makes two agent groups for each depot, `<depot>-builders` (work) and
`<depot>-reviewers` (check), one bead at a time each. Give each its agent
with `--bind`, a kind that already runs in the yard, and name the yard's
yardmaster, the crew member its `yardmaster` setting names, as the member of
`desk`:

    yardr line apply business --depot <depot> \
      --bind builders=<kind> --bind reviewers=<kind> \
      --members desk=<yardmaster>

A yard with no `backlog` yet is asked for its members too, and a delegated run
refuses whole while a question is open: add `--members backlog=<yardmaster>`.

`desk` is one group for the whole yard, made by the first apply and kept as it
stands after that. A yard that already has a people group for its yardmaster
alone, or a `desk` of its own for something else, can give the line such a
group instead, with `--group desk=<group>`.

Where the yardmaster's delegation is on
([docs/users.md](../../docs/users.md#the-yardmaster-for-the-operator)), the
yardmaster runs the same command for the operator on their mail, with
`--for <operator> --mail <seq>`, and no card. A second depot takes the same
command with its own name.

Apply it to a dir depot that no other line has set up. An apply keeps what a
depot already has: a depot that follows the `dir` line keeps that line's flow,
and its builders and reviewers keep their prompts.

In a yard that routes by [seats](../../docs/groups.md#seats), `work` goes to
the `builders` seat and `check` to the `reviewers` seat, as in every line, and
the two groups the apply makes stand unused unless a seat names them.
