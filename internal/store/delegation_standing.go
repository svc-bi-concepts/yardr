package store

// The standing leg of yardmaster_delegation (standing): the yardmaster runs,
// on its own initiative and with no mail cited, the deeds its sites mark
// Standing. It takes the delegated leg's shape without the cited mail: the
// same record and telling, for the operator the yard names, with mail 0.
// The settings it may change are the ones standingSetting lets through; the
// rest stay the operator's, as the delegated leg's keys do.

import (
	"context"
	"strconv"
	"strings"

	bolt "go.etcd.io/bbolt"
)

// standingOn reads whether the switch is set to standing. Unset, it is not:
// hosted reads only the delegated leg's switch, never the standing one.
func standingOn(tx *bolt.Tx) (bool, error) {
	var v string
	_, err := get(tx, bSettings, DelegationSetting, &v)
	return v == DelegationStanding, err
}

// standingSetting says whether a standing yardmaster may change the
// setting key on its own initiative: every setting but these. The switch itself
// is the operator's to set; operator names who holds every operator gate;
// yardmaster names whose delegation the yard runs; edge, router_addr,
// hosted, web_as and web_jwt_* open the yard to other parties or change
// who the web signs in as; telemetry sends the yard's counts off it, which
// only the operator opts in to.
func standingSetting(key string) bool {
	switch key {
	case DelegationSetting, OperatorSetting, YardmasterSetting, EdgeSetting, RouterAddrSetting, HostedSetting, WebAsSetting, TelemetrySetting:
		return false
	}
	return !strings.HasPrefix(key, "web_jwt_")
}

// standingIn is the standing run a write of actor is, nil where the write
// is no standing one: where the switch is not standing, where ctx carries
// a delegated run (its own leg judges it, delegatedIn), or where actor is
// not the yardmaster's pane (paneAuthor). A standing run cites no mail, so
// its record is for the operator the yard names, and its mail says so.
func standingIn(ctx context.Context, tx *bolt.Tx, actor string) (*DelegatedCall, error) {
	if _, ok := DelegationOf(ctx); ok {
		return nil, nil
	}
	if on, err := standingOn(tx); err != nil || !on {
		return nil, err
	}
	resolved, err := paneAuthor(tx, callerOf(ctx), actor)
	if err != nil {
		return nil, err
	}
	ym, err := yardmasterIn(tx)
	if err != nil {
		return nil, err
	}
	if resolved != ym || tx.Bucket(bCrew).Get([]byte(ym)) == nil {
		return nil, nil
	}
	operator, err := operatorIn(tx)
	if err != nil || operator == "" {
		return nil, err
	}
	return &DelegatedCall{For: operator}, nil
}

// standable is r with the standing leg beside it: where r refuses a deed
// its site marks Standing (Object.Standing), a write standingIn passes is
// let through. Under no other condition does it widen r, and it never
// reads the cited mail, which a standing run does not carry.
func standable(r rule) rule {
	return func(ctx context.Context, tx *bolt.Tx, actor string, act Action, obj Object) error {
		err := r(ctx, tx, actor, act, obj)
		if err == nil || !obj.Standing {
			return err
		}
		d, derr := standingIn(ctx, tx, actor)
		if derr != nil {
			return derr
		}
		if d == nil {
			return err
		}
		return nil
	}
}

// runCall is the run a write of the yardmaster's is, for its record: the
// delegated run its cited mail makes (delegated), else the standing run
// standingIn names, else nil, for an ordinary write.
func (w *wtx) runCall(ctx context.Context, actor string) (*DelegatedCall, error) {
	d, err := w.delegated(ctx, actor)
	if err != nil || d != nil {
		return d, err
	}
	return standingIn(ctx, w.Tx, actor)
}

// standingGroup says whether the standing leg carries a group setting:
// the delegated leg's, and its cmd and prompt, which the yardmaster's pane
// already runs in its own shell, so they give it no power it lacks.
// env_file and a runner change to or from exec stay the operator's.
func standingGroup(key string) bool { return groupDelegates[key] || key == "cmd" || key == "prompt" }

// crewDelegates are the crew settings it carries, the directory beside
// them, for a member other than the yardmaster (crewDelegate).
var crewDelegates = map[string]bool{"kind": true, "model": true, "args": true, "dir": true}

// crewDelegate says whether the delegated leg carries key of the crew
// member name: never on the yardmaster's own entry, whose teller would be
// the changed party (3.3).
func (w *wtx) crewDelegate(name, key string) bool {
	own, err := w.ownEntry(name)
	return err == nil && crewDelegates[key] && !own
}

// recordSourceLimitStanding records a standing run's change of a source's
// limit, from was to value: the setting that stood before, or none where
// the source had no limit set (was 0), which no source set puts back, so
// the taking-back names the operator's own terminal for it.
func (w *wtx) recordSourceLimitStanding(d *DelegatedCall, name, key, value string, was int) error {
	change := DelegatedChange{Key: key, Was: strconv.Itoa(was), Had: was > 0, Is: value, Has: true}
	back := "no limit was set before: taking it back is the operator's, in a terminal"
	if was > 0 {
		back = "yardr source set " + shellQuote(name) + " " + key + "=" + strconv.Itoa(was)
	}
	return w.recordDelegated(d, "source "+name, DelegatedBody{Changes: []DelegatedChange{change}, Back: back})
}

// recordSettingStanding records a standing run's change of a setting, from
// was (had says it was set) to value, when the write of ctx is a standing
// one: the taking-back is the setting as it stood, or an unset where none did.
func (w *wtx) recordSettingStanding(ctx context.Context, actor, key, value, was string, had bool) error {
	d, err := standingIn(ctx, w.Tx, actor)
	if err != nil || d == nil {
		return err
	}
	back := "yardr settings set " + shellQuote(key) + " \"\""
	if had {
		back = "yardr settings set " + shellQuote(key) + " " + shellQuote(was)
	}
	change := DelegatedChange{Key: key, Was: was, Had: had, Is: value, Has: value != ""}
	return w.recordDelegated(d, "setting "+key, DelegatedBody{Changes: []DelegatedChange{change}, Back: back})
}
