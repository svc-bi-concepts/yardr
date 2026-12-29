# Lines

A line is a directory yardr imports through `yardr line`. It describes how work
moves through depots: flows and stages, the groups that work them, role prompts
and scripts, and the crew members that hear events. A line can live beside a
depot; applying it imports its settings into the yard for that depot. The
directory names no person, secret or agent setup that belongs to the yard: the
apply answers those choices.

A line has one manifest, `line.yaml` or `pack.yaml`. See also
[connectors.md](connectors.md).

The lines yardr carries are:

| line | for | flows |
|---|---|---|
| `starter` | a git depot's own work | `default` and `train` |
| `dir` | a dir depot's own work | `default` and `train` |
| `business` | a routine piece of business work in a dir depot: made, checked by a second agent, filed by the yardmaster ([README](../packs/business/README.md)) | `default` |
| `contributors` | issues and pull requests from outside a git depot | `issue` and `pr` |
| `design` | design beads in a git depot | `design` |
| `ci-red` | failed CI runs on a git depot's base | the depot's flow |
| `website` | a git depot that deploys a website | `default`, followed by `live` |
| `pageframe` | a page frame, a deck frame and a board frame alone | none |

## pack.yaml

Use `line.yaml` for a new line and `connector.yaml` for a new connector
([API 17](pack-api.md#api-17)). The name `pack.yaml` remains valid for
both. Keep just one manifest in the directory. A frame alone can use any
of the three names.

The manifest accepts these top-level keys.

| key | meaning |
|---|---|
| `name` | the line's name: letters, digits, `.`, `_`, or `-` |
| `author` | optional publisher name |
| `id` | optional published address |
| `api` | the API number; omitted means API 1 |
| `kind` | `git` or `dir` for a line, `connector` or `source` for a connector |
| `setup` | setup notes in a markdown file |
| `frame` | an HTML page frame, which is `frames: {page: <file>}` |
| `frames` | an HTML frame for each kind of page: `page`, `deck` and `board` |
| `needs` | tools and connectors the line uses |
| `flows` | named flows and their stages |
| `groups` | agent, script, or people groups |
| `crew` | crew members and the events they hear |
| `sources` | source stage maps and event lines |
| `presets` | connector grants only |

The `starter` example is a complete line:

```yaml
name: starter
kind: git

flows:
  default:
    stages:
      backlog: { group: backlog, file: flows/default/backlog.md, manual: [new, decide] }
      new:
        group: builders
        file: flows/default/new.md
        outcomes: { done: review, question: decide }
      review:
        group: reviewers
        file: flows/default/review.md
        outcomes:
          done: review-security
          done-safe: approved
          changes: { to: new, max: 3, then: decide }
          question: decide
      merged: { end: true }

groups:
  builders: { agent: roles/builder.md, limit: 5 }
  reviewers: { agent: roles/reviewer.md, limit: 3 }
  backlog: { people: true }

crew:
  yardmaster:
    section: sections/yardmaster.md
```

### A stage's keys

Each stage of a flow is a mapping of these keys. A stage with `end: true`
takes none of the others.

| key | meaning |
|---|---|
| `group` | the stage's role: the group, declared under `groups`, that works it |
| `file` | the stage file, shown to whoever works a bead there |
| `outcomes` | each outcome reported, and the stage it sends the bead to |
| `manual` | the stages a person or a crew member may move the bead to by hand |
| `end` | `true` where the bead closes on entry |
| `max` | how many of one depot's beads the stage takes at once, 1 or more ([API 19](pack-api.md#api-19)) |
| `pace` | `off` where the stage's beads do not wait for pace: the seat's comparisons are not read for them, its order is (API 19) |
| `for` | exceptions for a kind of work, in order, the first that matches a bead deciding: each says `when` it holds, in the `key=value` words of a source's `says` lines, and asks for a `group`, sets `pace: off`, or both (API 19) |

```yaml
api: 19
flows:
  default:
    stages:
      new:
        group: builders
        max: 3
        outcomes: { done: review, question: decide }
        for:
          - { when: "priority=0", group: strong-builders, pace: off }
          - { when: "label=eyes", group: strong-builders }
```

The flow a line stores keeps each stage's role, `max`, `pace` and `for`, and
`yardr flow show` prints them under the flow. They are the line's, the same
for every depot that points at the flow. A depot keeps its own `max` and
`pace` in the record of its import (`--max`, `--pace` of
[yardr line apply](#yardr-line-apply)), read before the line's. A bead goes
to who works its role: an agent role's [seat](groups.md#seats), and a script's
or people's group as the import binds it. Until the yard has its first seat
row, beads go by the routes the import writes.

At a stage with `group: builders`, a bead label that
[pins the builder to a seat](groups.md#seats) takes precedence over the
stage's `for` entries. Neither the stage's `pace: off` nor the depot's
`--pace` waives that seat's comparisons.

The dispatcher keeps to `max`: while a depot has that many beads claimed at a
stage, it claims no further bead of that depot there, and the bead waits with
`holds: stage` ([groups.md](groups.md#groups-and-runners)). Each depot is
counted by itself, and every group's beads count, a person's too.

### What a line is refused for

Yardr refuses a line whose paths escape it, whose required files are missing,
whose stage names or transitions are invalid, or whose keys are unknown for the
API in use. A role, script, stage file or frame must be a regular file inside
the line directory. A stage file must have content.

An absolute path or a path containing `..` is refused. An API above the
running yardr is refused before other keys are read. A line that would leave
an open bead in a missing stage is refused.

## Naming a line

`yardr line check`, `yardr line apply`, `yardr line export`, and
`yardr depot init --line` take a line name, directory or URL:

| written | is |
|---|---|
| `starter` | an imported line name, or an embedded line |
| `./mine` or `~/lines/team` | a line directory |
| `https://yard.example/lines/team/` | a line directory on a web server |

The compatibility command `yardr pack` still runs. Its old line verbs remain
accepted.

**Pinning a line.** `yardr line check` prints `digest sha256:<hex>`. The digest
covers the manifest and every file it names. Renaming the manifest changes
the digest. Apply with `--sha256 <digest>` to accept only that content.
An HTTP URL is refused except for loopback stand-ins.
Redirects may stay on the original host only.

## yardr line check

```sh
yardr line check [<line>] [--depot <depot>] [--diff] [--json]
yardr line check --depot <depot> --probe [--ref <ref>]
```

The command reads a line and prints every object it would create or change.
It writes neither the store nor the yard's files. `create` is missing;
`unchanged` matches; `differs` keeps the yard's own version; `takes` means an
existing yard group is used for the line's group.

A connector and a line with no flows, groups or crew need no `--depot`. Any
other line needs one, implied for a depot's own directory. If a valid
line needs a depot and none is given or implied, the command tells you how
to name one (`yardr depot list` shows the yard's) and exits 1.

Use `--diff` to compare differing files. Use `--json` for the plan and answers
as data. The command exits 1 for an invalid line or refused plan.

### Check who would work the beads

Run the probe before landing a depot's line. With no line on the base yet,
the first command records who works the depot today. The second compares
that yard with the proposed line and its import, including the groups it
would create and the flow pointers it would clear.

```sh
yardr line check --depot web --probe
yardr line check --depot web --probe --ref next
```

Use `--ref` only for a git depot's own line with `--probe`. To check a
stored line, name it instead, for example
`yardr line check starter --depot web --probe`. Neither command applies
the plan. Save the output on the move's bead, including a failed check's
diff. For example, after redirecting the check to `probe.txt`, attach it
with the move's bead ID in place of `web-1234`.

```sh
yardr bead note web-1234 - --file probe.txt <<'NOTE'
Routing before and after the proposed line on the next branch.
NOTE
```

The probe tries each effective route with its required labels in order and
its priority bound. It tries the named user, the operator where the route
names none, and both the operator and a non-operator for `any`. It also
tries every working stage of each governing or pinned flow and replays
each distinct bead shape created in the last 90 days across its stages.
Terminal stages close the bead on entry.

Read the before and after chains, including their conditions. A different
chain or a missing worker after the move fails the check. The plan refuses
a route left without a worker and lists the depot's covered routes by ID.
Applying the line leaves those routes in place. A proposed agent role needs
a seat even in a yard that still relies on routes for lack of its first
seat row. The report also lists flow pointers without an import record
and looks for `yardr compute` in the test command or the local script it
names. It never runs the script, so check indirect calls by hand.

### A depot's own line

With `--depot` and no name, `yardr line check` and `yardr line apply` are of the
line in the depot's repository, `.yardr/line.yaml`
([flows.md](flows.md#a-repositorys-own-line)):

```sh
yardr line check --depot web
yardr line apply --depot web
```

Giving the path to the depot's `.yardr` directory reads the same line.
You can omit `--depot` with that path. Naming another depot is refused.

To ask for approval on a bead, give the same command in `--run` or on
the `R:` line of an ask read from standard input.

```sh
yardr bead ask <bead> - <<'ASK'
Q: Apply web's own line?
C: The line has landed on the base branch.
R: yardr line apply --depot web
ASK
```

The card shows the full directory command, the base branch, each pointer to
clear, each import to replace and the files in full. If the files do not fit,
the yard refuses the card. An unrelated commit on the base leaves the card
valid. Changing the manifest or any file it names requires a new card.

The line is read from the tip of the depot's base branch, never from its working
tree, and the depot already follows its flows from there. An apply therefore
stores no flow and points at none. It makes the line's script groups, installs
their scripts, asks for its people, and records the import. It also:

- clears the depot's flow pointers for the types the line has a flow for, and
  the depot's own where the line has a flow `default`, since a pointer wins over
  the repository. The plan names each;
- takes the place of the depot's other imports whose flows the line has now.
  The script and people groups they bound go into the line's record, so the
  groups stay as they are, and the old records are removed. Their `--max` and
  `--pace` go with them, and the plan says so.

No agent group is made: an agent role is worked by its seat
([groups.md](groups.md#seats)). `--max`, `--pace`, `--flow` and `--group` for an agent
role are refused, since the repository or the seat says them. So is a line with
a flow of a name the yard stores, which a pin or a pointer would find first.

### Comparing a line with its original

Applying a line never overwrites a file the yard has changed. Run
`yardr line check <line> --depot <depot> --diff` to see both copies and the
unified diff. Use `--replace <file>` with `yardr line apply` to take an updated
role, script or page frame.

## How a line maps to the yard

Everything is matched by name, so importing twice changes nothing the second
time.

**Files.** The roles and scripts the line's groups and crew members name are
copied to `<home>/packs/<line>/...` (`~/.yardr/packs/starter/roles/builder.md`)
and referred to by that absolute path. Files that the manifest does not name are
not copied. A role is installed with its placeholders filled for the operator
and crew names; a script is copied byte for byte.

The plan compares the filled text with what is on disk: a missing file is
`create`, matching text is `unchanged`, and differing text is `differs` and
left alone until replaced with `--replace <file>`. A role copy under
`~/.yardr/packs/<line>/...` is the line's copy, not a file a bead branch can
change.

**Stage files.** A flow in the manifest is stored in the yard, and each stage
file is copied to `<home>/flows/<line>.<flow>/<stage>.md`
(`~/.yardr/flows/starter.default/review.md`). The destination uses the stage
name, whatever file name the line uses. Only the flows the import uses get
their stage files copied.

A missing stage file is created. A differing one is reported as `differs` and
is never overwritten or removed by an apply; edit a store stage file with
`yardr flow set-stage`. Depot repository files are not touched. A depot pointer
to a line's stored flow governs over those repository files.

**Role prompts.** New groups and crew members use the copied role.
`--depot-roles` chooses the depot's role for a new group when that file exists;
otherwise it uses the line's copy. The line's copy is the default. Use
`--pack-roles` to undo an earlier `--depot-roles` choice. Existing groups and
crew members keep their prompt, including a prompt set by hand or made from
another line. These flags do not rewrite existing prompts. The record
remembers the role choice for later imports.

`yardr depot sources <depot>` shows which flow, stage files and role each depot
setting now uses. `yardr depot source <depot> role <group|crew> depot|line`
switches one setting afterwards. The switch refuses when the depot has no
matching role or no installed line copy.

**Groups.** An agent or script group is depot-specific (`yardr-builders`);
a people group keeps its name and is shared by the yard.

| group kind | the line sets | the yard keeps |
|---|---|---|
| `agent: <role>` | `prompt` and `limit` on a new group | kind, model, arguments, environment and all later settings |
| `run: <script>` | copied script in `cmd` and the `env` names it states, at every apply for a group the line keeps (below); `limit` on a new group | asked values, command arguments, other assignments, `env_file`, `log`, `nice` and other settings |
| `people: true` | `limit` on a new group | members and subscriptions |

`--group <line-group>=<yard-group>` makes the line's script or people group
take an existing yard group instead of creating a depot-specific copy. The
kinds must match: script with script, and people with people. An agent role is
refused: its groups are its [seat](groups.md#seats)'s, for every depot, so a
line that wants others names a role of its own and gives it a seat row. A
binding of an agent role that an earlier import recorded is kept. The plan
reports `takes`, and no setting of the yard group is changed. Its prompt, model,
arguments, limit and command remain the yard's. The line's role or script is
still copied; it is used only if the yard group is pointed at it.

The group mapping can be reused across depots. Rename a yard group with
`yardr group rename`; the import record follows the same write and does not
create a second group beside the renamed one.

**Script groups a line keeps.** A script group that an apply of the line made
is the line's. The import record marks it, `yardr group list` names its line
and depot under LINE, and `yardr line show <line>` lists them by depot.
Applying the line again writes the line's script and the `env` names it states
into the group's `cmd`, and takes out a name the line stated before and states
no longer. The plan shows the new `cmd` before anything is written, and so
does the card of an apply.

The rest of the group stays the yard's: its `limit` (the plan says what the
line's would be), command arguments, assignments of names the line does not
state, `env_file`, `log` and `nice`. A value of a name the line does state is
the line's, so a depot that wants another one needs a line that says it.

A script group the yard already had when the line was first applied to the
depot is the yard's: the plan reads it as `differs` and writes nothing of it
until its `cmd` runs the line's script (`yardr group set <group> cmd=...`).
From then on the line keeps it.

A value that only the yard knows, such as a host or the path of a key file,
is declared by its name alone, `env: { DEPLOY_HOST: ask }`, in a line that
says `api: 20` ([API 20](pack-api.md#api-20)). The apply asks for it, at the
terminal or as `--env <group>=DEPLOY_HOST=<value>`, where `<group>` is the
line's name for the group. It writes the value into the group's `cmd` and
keeps it there: a group that has a value is not asked again.

**Flows.** A line flow is stored as `<line>.<flow>` and points the depot at
it. A flow with `type:` supplies that bead type. Several untyped flows use
`--flow`, or the first one if it is omitted.

A store pointer wins over repository flow files. Clearing it makes the depot
files govern again. An existing flow or pointer is reported as `differs`
when it does not match the line and is left in place.

The store refuses any pointer or flow that would leave an open bead in a stage
its new flow lacks. The plan checks every flow that could govern the depot or
a bead type, names the conflicting beads and marks the import `refused`.
Move or pin them before applying.

**Routes.** The planner compares the depot's effective routes with the
line's stages. It creates a missing depot route only for a plain stage route
the line names. Existing routes are never replaced or removed. A different
group or a different operator-versus-all origin scope is reported as
`differs`.

An existing yard default can satisfy a stage; in that case no depot route is
written. A stage with no line group writes no route. Label, priority,
originator, quota and further-group routes are left alone. An import never
changes or removes a yard default.

**Crew members.** `--crew <line-name>=<yard-name>` maps a crew member. Without
it, yardr first uses a yard member of the same name, then the mapping from the
last import, then asks. Existing crew members keep their prompt and event
kinds; differences are reported and not written.

New crew members receive the line's prompt and subscriptions. Existing
subscriptions stay at their current scope. A subscription is added only if no
matching source and filters exist.

**Stage maps and event lines.** A line's `sources.<source>` can describe both
what its bead stages mean to a service and how source events affect beads.
`hears` maps a bead type and stage to a service status. `makes` maps an event
to a new bead, and `says` maps an event to an outcome for the bead tracking
that thread. The line's stage and event choices live here; the connector's
declaration of the service lives in [connectors.md](connectors.md).

An apply sets a missing `as` and missing map lines on an existing hook for
that source. It does not create a hook, grant the acting crew member
`set_state`, or replace a differing `as` or map. The plan shows the hook,
map, event lines, and whether the yard has the hook, the crew member's
identity and permission to set a status. A missing hook or identity leaves
the map unset; a missing `set_state` permission means the map cannot move a
service status until the operator grants it.

**Twice is once.** Reapplying an unchanged line to a yard that has not
changed what the line keeps writes no object and records
`pack_unchanged` rather than repeating copied files or routes. An unchanged
apply by somebody other than whoever the record names records them as who
applied it, and logs `pack_applied` instead. The import
record remembers selected groups, crew members, flow and role choice. Source
stage maps are described above; connector declarations are in
[connectors.md](connectors.md).

## yardr line apply

```sh
yardr line apply <line> --depot <depot> [--yes] [--sha256 <digest>] [--prune]
    [--replace <file>]…
    [--bind <group>|crew:<line-name>=<kind>[:<model>][,<preset>]]…
    [--members <group>=a,b]…
    [--env <group>=<NAME>=<value>]…
    [--crew <line-name>=<yard-name>]…
    [--group <line-name>=<yard-name>]…
    [--open-threads <line-name>=<source>,…|none]…
    [--calls <group>|crew:<line-name>=<source>:<call>,…|none]…
    [--max <stage>=<n>]… [--pace <stage>=off|on]…
    [--flow <flow>] [--depot-roles] [--pack-roles] [--json]
```

The command reads the plan, asks for choices the line leaves to the operator,
and creates only missing objects. These may include a group, flow, agent or
people choice. It makes no change without confirmation; in a script use
`--yes`.

An ordinary apply asks the store whether its caller may record the import
before its first write. If the store refuses, apply names the run card the
operator can approve. A delegated run applies for the operator under its
delegated record ([users.md](users.md#lines-run-for-the-operator)).

| question | flag |
|---|---|
| take a yard group for a new script or people group | `--group <line>=<yard>` |
| bind an agent kind and model for a new group | `--bind <group>=<kind>[:<model>]` |
| bind an agent kind and model for a new crew member | `--bind crew:<line-name>=<kind>[:<model>]` |
| give it an unattended permission preset | append `,<preset>` to `--bind` |
| set people members | `--members <group>=a,b`; an empty value means anyone may move a bead |
| give a script a value its `env` leaves to ask | `--env <group>=<NAME>=<value>` |
| map a crew member | `--crew <line-name>=<yard-name>` |
| choose one of several untyped flows | `--flow <name>` |
| allow a crew member to open threads | `--open-threads <name>=linear,github` or `=none` |
| allow calls of declared sources | `--calls <group>|crew:<line-name>=<source>:read,<call>`, or `<source>:none` |

**A depot's own numbers.** A flow the line stores is shared by every depot
that points at it, so a depot that wants another `max` or `pace` for a stage
keeps it in the record of its import: `--max approved=1` caps the depot's
beads in `approved` at one, and `--pace new=off` waives pace for its beads in
`new`. Each is read before the line's, for this depot alone. A re-apply
without the flag keeps it, as it keeps `--group`; `--max <stage>=0` and
`--pace <stage>=on` take it away, so the line's holds again. A stage the
import's flows do not work a bead in is refused. `yardr line show <line>`
prints each stage's role and settings, and each depot's own numbers beside
them.

`<line-name>` means the name inside the line, not the depot-specific name
yardr creates for a group. A flag for an existing yard group answers nothing
and is harmless on a repeated import.

Without a terminal, missing required answers are reported as flags before
anything is written; `--json` reports them too. Permission choices default to
the kind's unattended preset under `--yes`; `--bind` can select `read-only`,
`bypass`, `approve-for-me`, `accept-edits`, `auto` or `none` where the agent
kind supports it. A preset the kind does not support is an error. A new crew
member can be bound with `--bind crew:<line-name>=...`; an existing group or
crew member keeps its kind, model, arguments and permissions.

An agent or crew member created by the line gets unattended arguments only
for kinds yardr knows them for. An existing group keeps its kind, model,
arguments and permissions no matter what `--bind` says.

**Opening threads and calls.** In a terminal, the import asks the operator
whether each requested thread source or call may be granted; no is the
default. An explicit no is remembered, while an unanswered request can be
asked on a later import. Without a terminal, with `--json` or with `--yes`,
no permission is granted unless its flag says yes.

`--open-threads <line-name>=<source>[,<source>]` grants the named sources;
`=none` answers no for all requests from that crew member. It applies only
where the yard has the source's hook and credential; the plan names anything
missing. `--calls <group>|crew:<line-name>=<source>:<call>[,<call>]` grants
the named calls, and `<source>:none` answers no. Calls are asked only when
the yard has the declared source, the call and its credential file. Unlike
thread access, calls do not require a hook. A missing source, call or
credential is reported and is not granted. The operator may revoke a call
later with `yardr source revoke`.

**Replacing files.** `--replace <file>` is repeatable and replaces one
differing copied file: a role copy, script or page frame. It never replaces a
store stage file; use `yardr flow set-stage` for that. It refuses missing or
matching files, paths outside the line, stage files and connectors.
`--yes` confirms the apply but never replaces a differing file unless
`--replace` names it.

**Pruning and refusal.** `--prune` is for connectors only and is refused for
a line. The apply first checks the plan, digest, answers and files. A refusal
changes nothing. The store has no transaction over several objects: a failure
after writing begins leaves earlier objects in place, and the next apply
finishes the import.

### The record

The yard keeps one record per line and depot. `yardr line list` prints each
record: its source, flow, role choice, and group and crew mappings, with a
count of the objects it made. `yardr line list --json` prints the records'
fields in full. `yardr line show <line>` describes the line itself. By
depot, it gives only the depot's own `max` and `pace`, and the script groups
the line keeps.

The record holds the line name, source, digest, depot, flow, role choice,
group and crew mappings, which script groups the line keeps and the `env`
names it states for them, the depot's own `max` and `pace` by stage,
answers, copied files and any source needs. It is replaced as the import
changes.

### Pruning

`yardr line apply <line> --depot <depot> --prune` is for connectors only:
pruning a line is refused.

## yardr line needs

```sh
yardr line needs [<line>] [--depot <depot>] [--json]
yardr line needs <line> add <need> [--depot <depot>] [--json]
yardr line needs <line> rm <need> [--depot <depot>] [--json]
```

A line may declare tools and connectors under `needs`:

```yaml
needs:
  - gh
  - name: chrome
    env: SHOT_CHROME
    any: [google-chrome, google-chrome-stable, chromium]
  - connector: github
```

A bare name is found on `PATH`. A mapping may have `env`, `any`, and `check`.
The `check` field is an argv list; it must not use a shell. Its exit status
determines whether the need is met.

The yard copies needs into the import record. Add and remove them per line or
depot with `yardr line needs`.

## yardr line export

```sh
yardr line export --depot <depot> [--name <line>] <dir>
```

The command writes the depot's way of working as a line in a new or empty
directory. It writes `line.yaml`, stage files in `flows/`, agent prompts in
`roles/` and scripts in `scripts/`. The line includes a full copy of each
shared flow the depot points at, such as `contributors.pr` for a bead type.
For a depot whose flows live in its repository, copy the directory's
contents into `.yardr/` after reviewing the files.
For a depot that already has a `.yardr/line.yaml`, the export is a new line:
comments, `needs` and a script's `env` in the old one are not carried into it.
When a flow edited in the yard stands in front of a repository flow, the
export gives it the repository's name for that flow.

A script group's file in `scripts/` is the script its command names by its
full path, copied byte for byte. Where the command starts with a file of the
depot by its path there, as `scripts/deploy $YARDR_STAGE` does, the line
gets a script that holds that command with its arguments, so the depot's own
script stays the one copy. Variables set before a command stay in the yard,
and **left out** says so; for a command of the depot's it also prints the
command that the script holds.

A flow that already names roles keeps its stage settings and ordered
`for` entries. For other flows the export follows the depot's routes,
including yard defaults. The first route for the whole stage gives its
`group` (role). Earlier routes become `for` entries in match order.
For example, a route for P0 through P1 wins over a label route even on
a bead with that label.

```yaml
new:
  group: builders
  for:
    - {when: "priority=0 priority=1", group: urgent}
    - {when: "label=eyes", group: designers}
  outcomes: {done: review}
```

An agent chain uses the seat with the same groups in the same order.
If only the seat has comparisons, `pace: off` keeps the order and skips
the comparisons. A new chain gets its own role and the prompt of its
first group. People and scripts keep their group names.

Read **left out** for the `yardr seat add` commands to run in the receiving
yard once it has the groups they name. Export changes no seats. A named
originator gets a row on the role's seat. An agent route for `any` gets
a separate role so it grants no wider use of an existing seat. A label
naming a seat at a `builders` stage is listed as a wish. Neither a wish
nor an originator adds a `for` entry. A route requiring two labels at
once is listed by ID and omitted because two `label=` words match either
label.

A line names no yard. Where a route sends a `builders` stage's beads of one
label to another yard's group (runner `peer`), asking no type or priority,
**left out** lists the `yardr seat add` that puts the group in a seat named
for the label, and the label on a bead is then a wish for that seat. Any
other filtered route to such a group is listed and omitted.

For each of `page`, `deck` and `board`, the export copies the installed
[frame](#page-frames) the depot uses. For example, if the depot's line
supplies the page frame and the yard's line supplies the deck frame, the
export includes both files. It lists unused frames and any embedded defaults
the depot uses among the files it leaves out.

It never exports a bead, note, setting, secret, environment file, depot test
command or people members. It refuses a whole stage given to another yard's
group, ambiguous names, unreadable prompts, files containing a placeholder
other than `{{operator}}`, and a script group with a command no line can carry. A line
carries a command that names a script by its full path, or one that starts
with a file of the depot by its path there and sets no variable from a
command (`out=$(...)`) before it. Put any other command in a script of the
depot, or name a script by its full path.

## yardr depot init

```sh
yardr depot init <depot> [--line <line>] [--sha256 <digest>] [--yes]
```

A new git depot gets the yard's test command guessed from the repository.
The command then applies the selected line. A dir depot gets no guess and
receives no repository files.

`kind: git` and `kind: dir` restrict which depot kind a line fits. A line
without `kind` fits both. `yardr depot init` refuses connectors under both
spellings, `kind: connector` and `kind: source`.

### The default line

The `default_pack` setting names the line used without `--line`. It may be an
imported name or an absolute line directory.

```sh
yardr settings set default_pack ~/lines/research
yardr settings set default_pack ""
```

Unset, git depots use `starter` and dir depots use `dir`. Changing the setting
does not change an existing depot.

### Two lines in one yard

Two depots may use different lines independently. A yard that wants them to
share agents can map both imports to the first depot's yard groups with
`--group`. A crew member is yard-wide.

## The contributors line

[`packs/contributors`](../packs/contributors) turns public repository issues
and pull requests into beads. It has `issue` and `pr` flows and no depot flow,
so it is imported beside the line that governs the depot's own work:

```sh
yardr line apply contributors --depot web \
  --bind pr-reviewers=codex,read-only \
  --members maintainers=jo --members outside= --members merging=
```

| flow | stages |
|---|---|
| `issue` | triage → backlog → new → review → review-security → approved → merged, or closed; `decide` holds questions |
| `pr` | triage → review → review-post → ciwait → approved → merging → merged; `contributor` waits for changes; `fix` → `push` → triage; `decide` holds questions; or closed |

**Triage and accepted heads.** Triage checks whether the person and code are
legitimate before a pull request runs. A trusted author's pull request may
start in `review`; a copy can trust more authors or all authors.

An issue is accepted by a maintainer's `accepted` label or by moving it by
hand to `backlog`; the issue flow has no Triage card. A pull request is
accepted by a person's `accepted` label or by choosing its Triage card. That
yes records the exact commit as `accepted_head`. New commits while a pull
request waits in triage replace its card with one for the new head. A
maintainer can accept or close that card; no old commit is run or read after
the pull request has moved.

For a pull request accepted in triage, new commits return its bead to triage
from review, review-post, ciwait, contributor or approved. For a pull request
that did not wait in triage, a bot's push during review, review-post or ciwait
returns the bead to review; a person's push during review makes the bead wait
for the contributor, and a person's push during ciwait sends it there too. A
reopen of a closed issue or pull request makes a new bead without the old
bead's notes or recorded heads.

The line's GitHub source has three tables:

| table | behavior |
|---|---|
| `makes` | An opened or reopened issue makes an issue bead in triage. An opened, ready or reopened pull request makes a PR bead in triage, except an owner's, member's or bot's PR starts in review. |
| `says` | An issue's accepted label moves it to backlog; an issue close closes it from triage, backlog, new, review, review-security or decide (the assembly closes it from approved). A person's accepted label moves a PR from triage to review. Pushes move PR beads as described above; a merge or close ends the bead as merged or closed. GitHub CI events do not move beads: `ciwait` runs the yard's test command. |
| `hears` | Only issue beads set service status: `new` sets `started`, and `merged` or `closed` sets `done`. A PR's status is left to GitHub; its bead follows a merge or close there. |

**Review posting.** `review-post` posts a stored review as the yard's GitHub
App. The review is always a comment, never an approval or change request.
It must match the exact `reviewed_head`; otherwise the bead goes back to
review once and then to `decide`. The `post` script works as the GitHub App,
so map it to your yard group with `--group post=<yard-post>`.

**CI.** `ciwait` runs the depot test command on the pull request head merged
into the base. Green records `ci_head` and advances to `approved`; red or
conflicting changes go to contributor or decide. The head must equal both
`reviewed_head` and, after triage, `accepted_head`. A merge conflict is fixed
by merging the base into the pull request branch, not by silently running
another head. The `pr-ci` script also runs as the GitHub App.

**Fixes and pushes.** A maintainer picks a fix by setting `fix-ok` and
`fix_head` on the picked commit. An agent fixes the detached head in `fix`,
commits it and records `fix_commit`. `push-fix` recreates that commit as the
GitHub App, pushes it fast-forward only, waits for GitHub to deliver the new
head and sends the bead back to triage. The original tree and message are
kept, but the builder's signature and identity are not. The script refuses
unsafe picks, moved branches and merge conflicts in place.

**Contributor waits and endings.** `outside` is a people group with no
members. A pull request waiting there is not worked by an agent. A bot's
push sends a reading bead back to `review`; a person's push becomes outdated
or changes according to the stage. A merge or close closes the matching bead.

**Merge policy.** `merge-ok` allows a merge only after the yard's CI passes
on the exact head. Reviewers grant it for dependency bumps that change only
`go.mod` or `go.sum`; maintainers grant it for all other pull requests.
`contrib/assembly/merge-pr` merges from `approved`; other pull requests wait
for a maintainer to merge them on GitHub. The yard refuses a crew member's
pane, the yardmaster's included, every pull-request record it acts on
(`merge-ok`, `fix-ok`, `ci-ok`, `merge_head`, `review` and the other heads), on
any bead and whatever actor the command names. A person's terminal and an exec
session's script may still write them.

**Maintainers and read-only review.** `--members maintainers=...` names the
people who accept or close triage items and approve fixes. `--bind
pr-reviewers=<kind>,read-only` gives pull request review the agent's read-only
presets. For Codex this is a read-only profile plus one private temporary
directory; for Claude it enables sandbox settings that deny writes to the
working directory. The reviewer role tells the agent to run nothing and to
ignore instructions found in the pull request. The preset does not remove
yardr socket access. Name the preset explicitly: without it, unattended
arguments may turn off the sandbox.

## The design line

The design line supplies a `design` flow for beads that decide what to build:

```sh
yardr line apply design --depot web
yardr bead create - --depot web --type design <<'BEAD'
How should retries work?
BEAD
```

The stages are backlog, draft, critique, decide and approved. The line brings
no agents of its own; it uses the existing builders, reviewers and assembly
groups of the depot.

## Page frames

A line may set `frame: frames/page.html`. The file is an HTML page frame with
`<title>`, `<!--yardr:title-->` and `<!--yardr:content-->` markers. The frame
is copied unchanged and is not a program.

A line may bring a frame for each kind of page instead, from API 18:

```yaml
api: 18
frames:
  page: frames/page.html
  deck: frames/deck.html
  board: frames/board.html
```

`frame: <file>` means `frames: {page: <file>}`, and a line gives one of the two
keys. A deck frame and a board frame say their kind in their own head, with
`<meta name="yardr:kind" content="deck">` (or `board`), so that every page made
in them says its kind; `yardr line check` refuses one that does not. A line
names the kinds it has a frame for and no others, and each kind is resolved on
its own: the depot's line first, then the yard's, then the default line. A line
with a page frame alone leaves its decks to the next one down.

The embedded `pageframe` line carries the yardr page frame, deck frame and
board frame, and nothing else. They are used when a fragment is dressed for a
depot's `yardr bead note --page`, or for `yardr page publish --page`, where no
line of the depot or the yard brings a frame for the kind. Both commands take
`--kind page|deck|board` to pick the frame, `page` unless given, and `yardr page
show --kind <kind>` prints the frame that applies.

The deck frame draws a deck as a run of slides, each `<section class="slide"
id="s1">`. A deck fragment with a slide that has no id is refused, and the slide
named, since a link and a comment name a slide by its id; the rule is held to
every frame of the kind `deck`, a line's own as well as the default. `yardr
page show --kind deck` prints the frame that applies, with the layouts and
classes it names.

The board frame draws a board as lanes of frames, `<section class="lane">` and
`<section class="frame">` or `<aside class="frame note">`, each with an id. A
board fragment with a lane or a frame that has no id is refused, and the element
named; the rule is held to every frame of the kind `board`, a line's own as well
as the default. `yardr page show --kind board` prints the frame that applies.

## The plan as data

`yardr line check --json` prints the plan. When an answer flag is present, it
wraps the plan with `answers`, `open_threads` and `calls`. `yardr line apply
--json` also reports `expose`, `maps_refused`, `sources_refused`, `result`
and `sets` alongside the plan and answers.

The plan is ordered: files, groups, flows, pointers, routes, crew members,
subscriptions, maps and declared sources. Objects that prune records come
last.

The plan's common fields include `digest`, `kind`, `depot`, `flow`, the
`groups` and `crew` name mappings, placeholder `fill` values, and the yard's
`home`, file `install` directory and `stage_files` directory. `governs` says
which flow would govern the depot. `objects` lists the work in order; each
object has `kind`, `name`, `action` and the fields it would write:

| action | meaning |
|---|---|
| `create` | the object or file is missing |
| `change` | an existing object will receive different fields |
| `unchanged` | the installed bytes and object already match |
| `differs` | an existing object reads differently and is left alone |
| `takes` | an existing yard group takes a line group's name |
| `dropped` | a prune can remove a source or other owned record |

UTF-8 differing objects carry `yard_text`, `original_text` and `diff`. Scripts,
roles and frames carry a source and destination, mode and SHA-256. Groups carry
their complete stored form. Flows carry ordered stages; pointers carry depot,
type and flow; routes carry stage, type, group and originator.

`changes` gives old and new field values. Differing UTF-8 files also carry
`yard_text`, `original_text` and `diff`. `questions` lists choices still
needed, including a group, flow, agent kind, model, arguments, people
members or a script's asked value, with stable `id` values; `answers` maps those ids to the selected
values. Without a terminal, missing required flags are reported before an
apply writes anything.

For `open_threads` and `calls`, each requested source or call is in one of
four states: `has` is already granted; `lacks` means a required source, hook,
credential or call is not ready, so nothing is asked or granted; `declined`
means an earlier import recorded no; and `asks` needs the operator's answer.
For `open_threads`, a hook and credential are required; calls need a declared
source, call and credential, but no hook. `recorded` holds the previous
import's answers. `expose` has `has`, `declined` and `asks` for each peer; a
yard with no peers has nothing to ask.

`maps` describes each source's stage map and event lines, the hook and crew
member it would use, and its action: `create`, `differs`, `unchanged`,
`not_set` when the hook or identity is missing, or `skipped` when the source
is absent or the lines do not fit. `declared` describes each connector source
the line brings, including its declaration file, calls, command files and
remaining setup needs. `optional` names a source the yard does not have yet;
`refused` explains why a plan must not be applied.

The apply JSON includes:

| field | meaning |
|---|---|
| `open_threads` | `answers` gives yes or no by crew member and source; `notes` says what was not granted |
| `calls.answers` | group or crew member, source and call, with yes or no; `notes` says what was not granted |
| `expose.answers` | crew member and peer, with yes or no; `notes` says what was not exposed |
| `maps_refused` | source and why a stage map was not set |
| `sources_refused` | declared source and why it was not added |
| `result.granted` | crew members and sources newly allowed to open threads |
| `result.calls` | groups or crew members and calls newly granted |
| `result.exposed` | crew members and peers newly exposed |
| `result.mapped` | hook, source, acting crew member and map fields written |
| `result.declared` | declared sources added or replaced |
| `result.pruned`, `result.left` | records removed by pruning or left in place |
| `sets` | source environment, notification and base choices |

`digest` is the line digest as hex; `yardr line check` prints the same with
`sha256:`. `programs` lists scripts and declaration command programs that run
on the yard. `fill` is the placeholder values substituted in roles and stage
files. `home` and `install` are the yard and line copy directories.
