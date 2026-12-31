// The general run card: any yardr command no specific card fits, filed
// only by the yardmaster while the general_cards setting stands true,
// shown whole and unchecked, and carried out by the server as typed
// (internal/server/carry_general.go). The writer sends the command as
// verbatim words (AskRun.General); no line is split and no quoting is
// parsed, ever, so a command with spaces rides as one word. What the
// list carries is refused here, naming its own card as the only door;
// what the verbatim never-list names is refused before any row is
// read; an unknown form files and fails closed at the carrying out
// through the CLI's own validation.
package store

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	bolt "go.etcd.io/bbolt"
)

// generalDescription is the general card's one help line, fixed words.
const generalDescription = "a yardr command no card fits, shown whole and unchecked"

// generalTTL is how long a general card is good for.
const generalTTL = time.Hour

var bAskExpiries = []byte("ask_expiries") // <deadline RFC3339> NUL <bead uuid> NUL <ask seq> -> askDefaultRow

func init() { allBuckets = append(allBuckets, bAskExpiries) }

// generalRow is the general card's row, out of the list (runList): the
// general card stays out of RunCommands, and a build without it refuses
// the stored argv through its own unknownRun and alone paths, since
// filing refused every form a row carries.
var generalRow = runCommand{
	use:         "yardr <command> (a general card)",
	description: generalDescription,
	cardRun:     (*wtx).generalCard,
	stale:       (*wtx).generalStale,
	weigh:       generalWeight,
	runRun:      runGeneral,
}

// rowFor is the row of the stored run was with the command as it runs:
// the general row for a general card, and parseRun's row for any other.
func rowFor(was AskRun) (*runCommand, []string, error) {
	if was.General != nil {
		return &generalRow, was.General, nil
	}
	return parseRun(was.Argv)
}

// generalWeight weighs every general card code: approving runs a
// command the yard has not checked, as the operator. It is strong
// (StrongWeight) on that class alone.
func generalWeight(_ *wtx, run AskRun) ([]AskWeight, error) {
	if run.Shell {
		return []AskWeight{weighs(WeightCode, "a shell line of the yard's machine, shown whole and unchecked: "+run.Command())}, nil
	}
	return []AskWeight{weighs(WeightCode, "a yardr command no card fits, shown whole and unchecked: "+runCommandLine(run.Argv))}, nil
}

// runGeneral records the approval's carrying out: the server runs the
// command after this write (needsCarry), so the answer stands pending.
func runGeneral(_ context.Context, _ *wtx, _ AskRun, _ string, _ *approvedOn) (string, error) {
	return CarryPending, nil
}

// generalCard is the general row's card: at the asking, good for
// generalTTL from now; at an approval, held to the deadline the ask
// stored, which generalStale enforces.
func (w *wtx) generalCard(run AskRun, asking bool) (AskRun, error) {
	words := run.General
	if words == nil {
		words = run.Argv
	}
	if asking {
		return generalCardFor(words, now().Add(generalTTL), run.Shell), nil
	}
	expiry, err := time.Parse(time.RFC3339, run.Seen["general expires"])
	if err != nil {
		return AskRun{}, fmt.Errorf("the card holds no general expiry the yard wrote")
	}
	return generalCardFor(words, expiry, run.Shell), nil
}

// generalCardFor is the stored general card of words, good until
// expiry: the words whole as both Argv and General, the fixed
// description, the unchecked sentences with the words numbered, and
// the deadline alone in Seen. Nothing the writer sent beside the words
// stands. A shell card's is shellCardFor's.
func generalCardFor(words []string, expiry time.Time, shell bool) AskRun {
	if shell {
		return *shellCardFor(words, expiry)
	}
	words = slices.Clone(words)
	return AskRun{
		Argv:        words,
		General:     words,
		Description: generalDescription,
		Does:        generalDoes(words, expiry),
		Seen:        map[string]string{"general expires": expiry.UTC().Format(time.RFC3339)},
	}
}

// generalDoes are the general card's sentences: the yard has not
// checked the command, no way back is shown, the good-until time, what
// the command prints is told to the asker, then the words, one a line
// as n: (len) word, each through Letters, a word past 128 characters
// cut with its head and tail and the cut marked, and a log= or prompt=
// word marked not read by the yard.
func generalDoes(words []string, expiry time.Time) []string {
	does := []string{
		"The yard has not checked this command: approving runs it as typed, as the operator.",
		"No way back is shown: nothing here says how to undo it.",
		fmt.Sprintf("It is good until %s.", expiry.Local().Format("15:04:05")),
		"What the command prints is told to the asker.",
	}
	for i, word := range words {
		does = append(does, fmt.Sprintf("%d: (%d) %s", i+1, utf8.RuneCountInString(word), generalWordShown(word)))
	}
	return does
}

// generalWordShown is one word of a general card as it is shown: through
// Letters, cut past 128 characters to its first and last 64 with the
// cut and the full length marked, and a log= or prompt= word marked as
// not read by the yard.
func generalWordShown(word string) string {
	shown := Letters(word)
	if runes := []rune(shown); len(runes) > 128 {
		shown = string(runes[:64]) + fmt.Sprintf("…[+%d cut]…", len(runes)-128) + string(runes[len(runes)-64:])
	}
	if _, ok := generalFileWord(word); ok {
		shown += " (not read by the yard)"
	}
	return shown
}

// generalFileWord is the value of a log= or prompt= word, a --set
// word's included: the file the word names, which the card marks unread.
func generalFileWord(word string) (string, bool) {
	candidate := word
	if value, ok := strings.CutPrefix(candidate, "--set="); ok {
		candidate = value
	}
	for _, key := range []string{"log=", "prompt="} {
		if value, ok := strings.CutPrefix(candidate, key); ok {
			return value, true
		}
	}
	return "", false
}

// generalEnvFileWord says whether the word opens env_file=, a --set
// word's included: a file of secrets no card can show.
func generalEnvFileWord(word string) bool {
	candidate := word
	if value, ok := strings.CutPrefix(candidate, "--set="); ok {
		candidate = value
	}
	return strings.HasPrefix(candidate, "env_file=")
}

// GeneralCardsSetting says the yardmaster may file a general run card
// (this file); on unset, it never rides a card (settingAsk: Alone).
const GeneralCardsSetting = "general_cards"

// checkGeneralCards takes the general_cards setting's two values.
func checkGeneralCards(v string) error {
	if v != "true" && v != "false" {
		return fmt.Errorf("%s %q: true or false", GeneralCardsSetting, v)
	}
	return nil
}

// askedGeneral checks a general run ask written by actor for to, and
// answers it as the ask stores it: the verbatim words whole as both
// Argv and General, with the yard's unchecked sentences. It runs the
// pane and known-actor guards askedRun runs, then the yardmaster and
// general_cards gates, the form rules, the verbatim never-list, the
// alone match on the verbatim words and refusal (a), in that order.
// Beside-argv fields the writer sent are thrown away, as askedRun
// throws the others.
func (w *wtx) askedGeneral(ctx context.Context, run AskRun, to, actor string) (*AskRun, error) {
	if len(run.Argv) > 0 {
		return nil, fmt.Errorf("a general run ask takes its command as verbatim words alone (General), with Argv empty: file it with --run-word, one word a use, or as G: lines on stdin, not with --run")
	}
	const whose = "a command for the operator to approve is proposed by a crew member or a user of the yard"
	sess, err := paneSession(w.Tx, callerOf(ctx))
	if err != nil {
		return nil, err
	}
	if sess != nil && !sess.Manual() {
		return nil, fmt.Errorf("%s; this is the session %s of a bead's agent: say what is needed in a note on the bead (yardr bead note)", whose, sess.ID)
	}
	if err := startingRefused(w.Tx, sessionOf(ctx)); err != nil {
		return nil, err
	}
	if w.Bucket(bCrew).Get([]byte(actor)) == nil && w.Bucket(bUsers).Get([]byte(actor)) == nil {
		return nil, fmt.Errorf("%s; this is %s: say what is needed in a note on the bead (yardr bead note)", whose, or(actor, "nobody"))
	}
	ym, err := yardmasterIn(w.Tx)
	if err != nil {
		return nil, err
	}
	if actor != ym {
		return nil, fmt.Errorf("a general run card is the yardmaster's (%s) to file: this is %s", ym, or(actor, "nobody"))
	}
	ops, err := operatorsIn(w.Tx)
	if err != nil {
		return nil, err
	}
	if ops.none() {
		return nil, fmt.Errorf("a command is the operator's to approve, and this yard has none: yardr settings set operator <name>")
	}
	if !ops.is(to) {
		return nil, fmt.Errorf("a general run card is %s to approve (%s): the yard runs it as them, so %s cannot be asked to", ops.article(), ops, to)
	}
	if run.Shell {
		return w.askedShell(run)
	}
	words := slices.Clone(run.General)
	if len(words) > 0 && words[0] == "yardr" {
		words = words[1:]
	}
	if len(words) == 0 {
		return nil, fmt.Errorf("a general run card names no command: give the command as verbatim words, one word a --run-word or a G: line")
	}
	if err := w.generalRefusal(ctx, words, actor); err != nil {
		return nil, err
	}
	if c, _, err := parseRow(words); err == nil {
		return nil, fmt.Errorf("%s has its own card (%s): the specific card is the only door, so file it with --run, not as a general card", runCommandLine(words), c.use)
	}
	card := generalCardFor(words, now().Add(generalTTL), false)
	return &card, nil
}

// generalRefusal checks whether general cards are on and the words fit: a
// refused typed card names them by it too (door).
func (w *wtx) generalRefusal(ctx context.Context, words []string, actor string) error {
	if strings.HasPrefix(words[0], "-") {
		// The never-list and the alone match read the command from the
		// first words; the CLI finds it past a flag, and the carrying out
		// refuses any flag among them (internal/cli/generalcard.go).
		return fmt.Errorf("a general run card names its command first, with no flag before it: put %s after the command's words", words[0])
	}
	for _, word := range words {
		if strings.ContainsFunc(word, unicode.IsControl) {
			return fmt.Errorf("a general run card shows every word whole, and a word holds a control character the card cannot show: %s", runCommandLine(words))
		}
		if word == "-" {
			return fmt.Errorf("a general run card carries no standard input: a lone - word reads it, and the yard carries none, so name the words the command takes instead")
		}
		if word == "--actor" || word == "--home" || strings.HasPrefix(word, "--actor=") || strings.HasPrefix(word, "--home=") {
			return fmt.Errorf("a general run card never names --actor or --home: the yard runs the command as the operator who approves it, from the yard's home")
		}
		if value, ok := generalFileWord(word); ok && !strings.HasPrefix(value, "/") {
			return fmt.Errorf("a general run card names a file the yard has not read only as an absolute path, so the card and the run read the one file: %s is relative", word)
		}
		if generalEnvFileWord(word) {
			return fmt.Errorf("a general run card never names env_file: that file holds secrets no card can show; a group's values go on its secret card (--secret-group <group> --env NAME,NAME), and a source's credential goes on its secret card (--secret <source>, with --for-crew <member> for a crew member's own)")
		}
	}
	if w.settingValue(HostedSetting) == "true" && hostingOnly(words) {
		// Do not echo these words: they can hold an edge code or a machine path.
		return fmt.Errorf("a general card never carries this command: this is the hosting service's on a hosted yard")
	}
	err := generalNever(words)
	if err == nil {
		err = w.matchAlone(ctx, words, actor, true)
	}
	if _, ok := err.(apart); ok {
		return fmt.Errorf("%v: it is %s, and no card carries it", err, w.whose())
	}
	if err == nil && w.settingValue(GeneralCardsSetting) == "false" {
		return fmt.Errorf("general run cards are off: the operator turned them off, and turns them on again in footplate's settings, on the hosted web's Config page or on the yard's machine with yardr settings set %s true", GeneralCardsSetting)
	}
	return err
}

// generalNever refuses the verbatim words the general card never
// carries, before and independent of parseRow: what settles another
// ask, what rewrites the approval machinery, and what acts on a seq,
// thread, file or credential the card does not show. An unknown form
// is no refusal here: it files and fails closed at the carrying out
// through the CLI's own validation.
func generalNever(words []string) error {
	line := runCommandLine(words)
	flagWord := func(flag string) bool {
		return slices.ContainsFunc(words, func(word string) bool { return word == flag || strings.HasPrefix(word, flag+"=") })
	}
	switch {
	case len(words) >= 2 && words[0] == "bead" && (words[1] == "answer" || words[1] == "ask" && slices.Contains(words, "--take-back")):
		return fmt.Errorf("a general card never carries %s: an ask that settles another ask is answered in person, never carried", line)
	case words[0] == "upgrade":
		return apart{fmt.Errorf("a general card never carries %s, which rewrites the yard itself", line)}
	case words[0] == "watch":
		return fmt.Errorf("a general card never carries %s: watch never returns, and the yard carries one command at a time", line)
	case words[0] == "down" || words[0] == "uninstall" || words[0] == "daemon" || words[0] == "server":
		return apart{fmt.Errorf("a general card never carries %s, since a carried stop kills the server that carries it and would run again at the next start", line)}
	case words[0] == "reply" || words[0] == "react" || words[0] == "inbox":
		return fmt.Errorf("a general card never carries %s: it acts on a seq or thread the card does not show, and as the operator it reads as their own word", line)
	case len(words) >= 2 && words[0] == "user" && words[1] == "key":
		return fmt.Errorf("a general card never carries %s: a user's address is typed unseen, and no card shows it", line)
	}
	if len(words) >= 1 && words[0] == "mail" && (flagWord("--with") || flagWord("--file")) {
		return fmt.Errorf("a general card never carries %s: --with and --file name a thread or a file the card does not show", line)
	}
	if words[0] == "call" && flagWord("--as") {
		return fmt.Errorf("a general card never carries %s: --as spends another person's credential, which no unchecked card carries", line)
	}
	if len(words) >= 2 && words[0] == "settings" && words[1] == "set" {
		if len(words) < 3 {
			return fmt.Errorf("a general card never carries %s: it names no setting", line)
		}
		// Some keys are Askable for some values only (settingSetAsk), read from
		// a card's own four words: no other form is a card, so none has a value.
		key, _, _ := strings.Cut(words[2], "=")
		var value string
		if len(words) == 4 {
			value = words[3]
		}
		if _, ok := SettingOf(key); !ok {
			return fmt.Errorf("no setting %q; there is: %s", key, strings.Join(SettingKeys(), ", "))
		}
		if settingSetAsk(key, value) == Alone {
			never := fmt.Errorf("a general card never carries %s", line)
			if _, ok := Switches[key]; ok {
				return fmt.Errorf("%v: %s is the operator's own switch, in footplate's settings or on the hosted web's Config page", never, key)
			} else if unset, ok := unsetReads[key]; ok {
				return fmt.Errorf("%v: a card of the list sets %s to a value it takes (--run settings set), and unset it reads as %s", never, key, unset)
			}
			return apart{never}
		}
	}
	if len(words) >= 2 && words[0] == "source" && words[1] == "set" {
		for _, word := range words {
			candidate := word
			if value, ok := strings.CutPrefix(candidate, "--set="); ok {
				candidate = value
			}
			if candidate == "env_file" || candidate == "mint_command" ||
				strings.HasPrefix(candidate, "env_file=") || strings.HasPrefix(candidate, "mint_command=") {
				return fmt.Errorf("a general card never carries %s: env_file and mint_command name a credential's file or mint no card can show, and the credential goes on the source's secret card (--secret <source>)", line)
			}
		}
		if !slices.ContainsFunc(words, func(word string) bool { return strings.Contains(word, "=") }) {
			return fmt.Errorf("a general card never carries %s: it names no setting of the source", line)
		}
	}
	return nil
}

// unsetReads are the settings a card sets by value and never unsets
// (settingSetAsk), each with the value that means the same.
var unsetReads = map[string]string{AskDefaultsSetting: "off", AskDefaultMinSetting: "1h", DiskKeepGBSetting: strconv.Itoa(DefaultDiskKeepGB), DelegationSetting: "off, or mail on a hosted yard"}

// hostingOnly is whether the words cut a yard off its edge, the one door a
// hosted yard's people have, or name a secret file of a machine they cannot reach.
func hostingOnly(words []string) bool {
	command := strings.Join(words[:min(2, len(words))], " ")
	return command == "edge connect" || command == "edge disconnect" || command == "hook add" &&
		slices.ContainsFunc(words, func(word string) bool { return word == "--secret-file" || strings.HasPrefix(word, "--secret-file=") })
}

// generalStale says why the approval of the general ask seq is refused:
// its deadline has passed. There is no yard-changed rule: before the
// deadline the approval is held to the fresh card and carries on.
func (w *wtx) generalStale(seq uint64, was, _ AskRun) error {
	expiry, err := time.Parse(time.RFC3339, was.Seen["general expires"])
	if err != nil {
		return fmt.Errorf("ask %d holds no general expiry the yard wrote. %s", seq, nothingRan)
	}
	if was.Shell && w.settingValue(ShellCardsSetting) != "true" {
		return fmt.Errorf("ask %d: shell cards are off: nothing ran", seq)
	}
	if !now().Before(expiry) {
		return fmt.Errorf("ask %d was good until %s and that time has passed: the general card has expired. %s", seq, expiry.Local().Format("15:04:05"), nothingRan)
	}
	return nil
}

// ExpireGeneralCards takes back open and put-aside general run cards whose
// deadline has passed, on open beads and closed ones, and reports how many. It
// reads the rows of bAskExpiries that are due and writes only for them: a row
// is deleted with its card's take-back, or alone when its card is answered,
// declined or taken back already, or its bead is gone. A row that fails stays
// for the next pass and holds up no other.
func (s *Store) ExpireGeneralCards(ctx context.Context) (int, error) {
	var due []askDefaultDue
	if err := s.read(func(tx *bolt.Tx) (err error) {
		due, _, err = askRowsDue(tx, bAskExpiries, now())
		return err
	}); err != nil {
		return 0, err
	}
	ttl := generalTTL.String()
	if generalTTL == time.Hour {
		ttl = "an hour"
	}
	n := 0
	var failed error
	for _, d := range due {
		unlock := s.lockAsk(d.Bead, d.Ask)
		took := false
		err := s.write(func(w *wtx) error {
			took = false
			var row beadRow
			ok, err := get(w.Tx, bBeads, d.Bead, &row)
			if err != nil {
				return err
			}
			if ok {
				notes, err := beadNotes(w.Tx, row.UUID)
				if err != nil {
					return err
				}
				for _, r := range ResolveAsks(notes, now()) {
					if r.Note.Seq != d.Ask || r.AskErr != nil || !stands(r) {
						continue
					}
					if err := w.yardTakesBack(&row, d.Ask, fmt.Sprintf("It ran out at %s, %s after it was asked: nothing ran. Ask again if it is still wanted.", d.By.Local().Format("15:04:05"), ttl)); err != nil {
						return err
					}
					took = true
				}
			}
			return w.Bucket(bAskExpiries).Delete([]byte(d.key))
		})
		unlock()
		if err != nil {
			if failed == nil {
				failed = fmt.Errorf("ask %d on bead %s: %w", d.Ask, d.Bead, err)
			}
			continue
		}
		if took {
			n++
		}
	}
	return n, failed
}
