package store_test

import (
	"os"
	"strings"
	"testing"

	"yardr.dev/yardr/internal/store"
)

// standingYard is delegationYard with the switch set to standing: the
// yardmaster runs the standing deeds on its own initiative, with no mail
// cited.
func standingYard(t *testing.T) *delegationYard {
	t.Helper()
	y := newDelegationYard(t)
	if err := y.api.SetSetting(y.ctx, store.DelegationSetting, store.DelegationStanding, "jo"); err != nil {
		t.Fatal(err)
	}
	return y
}

// The switch takes standing as a value of its own, and nothing else
// beyond true and false.
func TestDelegationSwitchStandingValue(t *testing.T) {
	t.Parallel()
	y := newDelegationYard(t)
	if err := y.api.SetSetting(y.ctx, store.DelegationSetting, store.DelegationStanding, "jo"); err != nil {
		t.Fatalf("standing refused: %v", err)
	}
	if err := y.api.SetSetting(y.ctx, store.DelegationSetting, "maybe", "jo"); err == nil {
		t.Error("the switch took a value it does not know")
	}
}

// Standing is on as true is: a delegated run on the operator's mail still
// runs, and is recorded as one, under the standing switch.
func TestStandingKeepsDelegatedRuns(t *testing.T) {
	t.Parallel()
	y := standingYard(t)
	if _, err := y.api.SetGroup(y.as(y.mail, "yardr group set builders model=opus"), "builders", store.GroupEdit{Set: map[string]any{"model": "opus"}}, "yardmaster"); err != nil {
		t.Fatalf("delegated run under standing: %v", err)
	}
	if rec := y.latestRecord(t); rec.Mail != y.mail {
		t.Errorf("record cites mail %d, want %d", rec.Mail, y.mail)
	}
}

// Without the switch on standing, the yardmaster's settings change is
// refused, as before; with standing it runs, and leaves a record that
// cites no mail and says how to take it back.
func TestStandingSettingsRun(t *testing.T) {
	t.Parallel()
	y := newDelegationYard(t)
	if err := y.api.SetSetting(y.ctx, store.NoteSetting, "hello", "yardmaster"); err == nil {
		t.Fatal("the yardmaster changed a setting under the true switch")
	}
	if err := y.api.SetSetting(y.ctx, store.DelegationSetting, store.DelegationStanding, "jo"); err != nil {
		t.Fatal(err)
	}
	if err := y.api.SetSetting(y.ctx, store.NoteSetting, "hello", "yardmaster"); err != nil {
		t.Fatalf("standing yardmaster refused operator_note: %v", err)
	}
	rec := y.latestRecord(t)
	if rec.For != "jo" || rec.Mail != 0 || rec.Of != "setting "+store.NoteSetting {
		t.Errorf("record = %+v, want a standing run for jo of the setting", rec)
	}
	if !strings.Contains(rec.Back, "yardr settings set "+store.NoteSetting) {
		t.Errorf("taking-back = %q", rec.Back)
	}
}

// The settings a standing yardmaster may not change stay the operator's:
// the switch, the operator and the yardmaster, the edge, the router, the
// hosted and web settings. A clerk, who is no yardmaster, changes none.
func TestStandingSettingsRefused(t *testing.T) {
	t.Parallel()
	y := standingYard(t)
	for key, value := range map[string]string{
		store.DelegationSetting:  "false",
		store.OperatorSetting:    "ada",
		store.YardmasterSetting:  "clerk",
		store.EdgeSetting:        "https://edge.example",
		store.RouterAddrSetting:  "https://router.example",
		store.HostedSetting:      "false",
		store.WebAsSetting:       "ada",
		store.TelemetrySetting:   "true",
		store.WebJWTUsersSetting: "ada=ada@example.net",
	} {
		if err := y.api.SetSetting(y.ctx, key, value, "yardmaster"); err == nil {
			t.Errorf("the standing yardmaster set %s", key)
		}
	}
	if err := y.api.SetSetting(y.ctx, store.NoteSetting, "hi", "clerk"); err == nil {
		t.Error("a crew member who is no yardmaster changed a setting under standing")
	}
}

// Source limits run under standing; the credential's source and where it
// is sent do not, and nothing is recorded for a refused write.
func TestStandingSourceLimits(t *testing.T) {
	t.Parallel()
	y := standingYard(t)
	if _, err := y.api.SetSource(y.ctx, "pushover", store.SourceCallsPerHour, "30", "yardmaster"); err != nil {
		t.Fatalf("standing yardmaster refused calls_per_hour: %v", err)
	}
	rec := y.latestRecord(t)
	if rec.Of != "source pushover" || rec.Mail != 0 || !strings.Contains(rec.Back, "taking it back is the operator's") {
		t.Errorf("record = %+v, want a standing source run", rec)
	}
	before, err := y.api.Head(y.ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{store.SourceEnvFile, store.SourceMintCommand} {
		if _, err := y.api.SetSource(y.ctx, "pushover", key, "x", "yardmaster"); err == nil {
			t.Errorf("the standing yardmaster set a source's %s", key)
		}
	}
	if after, _ := y.api.Head(y.ctx); after != before {
		t.Error("a refused source write wrote the journal")
	}
}

// A group's prompt, and a depot's test command, run under standing; a
// group's runner and a depot's path stay the operator's.
func TestStandingGroupsAndDepots(t *testing.T) {
	t.Parallel()
	y := standingYard(t)
	if _, err := y.api.SetGroup(y.ctx, "builders", store.GroupEdit{Set: map[string]any{"prompt": "be brief"}}, "yardmaster"); err != nil {
		t.Fatalf("standing yardmaster refused group prompt: %v", err)
	}
	if rec := y.latestRecord(t); rec.Of != "group builders" || rec.Mail != 0 {
		t.Errorf("record = %+v, want a standing group run", rec)
	}
	if err := y.api.PutGroup(y.ctx, store.Group{Name: "builders", Runner: "exec", Config: map[string]any{"kind": "claude", "model": "sonnet"}}, "yardmaster"); err == nil {
		t.Error("the standing yardmaster changed a group's runner to exec")
	}
	d, err := y.api.GetDepot(y.ctx, "shed")
	if err != nil {
		t.Fatal(err)
	}
	d.Test = "sh .yardr/test"
	if err := y.api.PutDepot(y.ctx, *d, "yardmaster"); err != nil {
		t.Fatalf("standing yardmaster refused depot test: %v", err)
	}
	d.Path = t.TempDir()
	if err := y.api.PutDepot(y.ctx, *d, "yardmaster"); err == nil {
		t.Error("the standing yardmaster moved a depot's path")
	}
	if err := y.api.PutDepot(y.ctx, store.Depot{Name: "lab", Path: t.TempDir(), Base: "origin/main", Test: "make test"}, "yardmaster"); err != nil {
		t.Fatalf("standing yardmaster refused a new depot with a test command: %v", err)
	}
}

// The switch's card, proposed by a member, weighs trust as true does.
func TestStandingSwitchAskWeighs(t *testing.T) {
	t.Parallel()
	y := newDelegationYard(t)
	b, err := y.api.CreateBead(y.ctx, store.NewBead{Title: "standing"}, "jo")
	if err != nil {
		t.Fatal(err)
	}
	seq, err := y.api.AddAsk(y.ctx, b.ID, store.Ask{Question: "standing?", To: "jo", Context: []string{"the yardmaster's hands"}, Run: &store.AskRun{Argv: strings.Fields("settings set yardmaster_delegation standing")}}, "ada")
	if err != nil {
		t.Fatalf("standing is not proposable: %v", err)
	}
	if w := y.askWeight(t, b.ID, seq); !store.StrongWeight(w) {
		t.Errorf("standing weighs %v, want a strong weight", w)
	}
}

// The standing leg follows the pane a write comes from: the yardmaster's
// pane may change a setting, the same pane as a clerk may not, whatever
// actor says.
func TestStandingFollowsThePane(t *testing.T) {
	t.Parallel()
	if os.Getenv("YARDR_TEST_RPC") != "" {
		t.Skip("one RPC test process cannot represent two panes")
	}
	y := standingYard(t)
	pane, shell := paneCtx(t, y.ctx)
	if err := y.api.CrewStartingFor(y.ctx, "yardmaster", "", shell); err != nil {
		t.Fatal(err)
	}
	if err := y.api.SetSetting(pane, store.NoteSetting, "hi", "clerk"); err != nil {
		t.Fatalf("the yardmaster's pane refused under standing: %v", err)
	}
	if err := y.api.CrewStartingFor(y.ctx, "clerk", "", shell); err != nil {
		t.Fatal(err)
	}
	if err := y.api.SetSetting(pane, store.NoteSetting, "bye", "yardmaster"); err == nil {
		t.Error("a clerk's pane changed a setting as the yardmaster")
	}
}
