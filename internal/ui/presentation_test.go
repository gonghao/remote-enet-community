package ui

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"remote-enet/internal/app"
	"remote-enet/internal/carside"
	"remote-enet/internal/checkup"
	"remote-enet/internal/locales"
	"remote-enet/internal/pairing"
	"remote-enet/internal/settings"
)

func presentationNIC(name, prefix string) carside.NIC {
	p := netip.MustParsePrefix(prefix)
	return carside.NIC{Name: name, Address: p.Addr(), Prefix: p.Masked()}
}

func TestPresentationSelectionKeepsSavedAddressAndResolvesAutomatic(t *testing.T) {
	cfg := operatorConfig()
	cfg.Operator.Bind = "10.99.0.9"
	var saved []settings.Config
	v := New(cfg, Actions{Save: func(c settings.Config) { saved = append(saved, c) }, Refresh: func() {}})
	lan := presentationNIC("Ethernet", "192.168.1.10/24")
	nics := []carside.NIC{presentationNIC("lo", "127.0.0.1/8"), lan, presentationNIC("USB", "169.254.20.1/16")}
	v.SetState(State{NICs: nics})
	tt := ui.NewTester(v.Render, 1080, 1400)
	openSettings(t, tt)
	if !tt.HasText("10.99.0.9 (saved selection)") || v.dirty() {
		t.Fatal("a missing saved presentation IPv4 was replaced")
	}
	click(t, tt, "Presentation IPv4 selection")
	for _, label := range []string{"Automatic · 192.168.1.10", "lo · 127.0.0.1", "Ethernet · 192.168.1.10", "USB · 169.254.20.1"} {
		if !tt.HasText(label) {
			t.Fatalf("missing presentation choice %q", label)
		}
	}
	click(t, tt, "lo · 127.0.0.1")
	if v.draft.Operator.Bind != "127.0.0.1" || !v.dirty() || len(saved) != 0 {
		t.Fatalf("explicit choice did not edit only the draft: %q", v.draft.Operator.Bind)
	}
	click(t, tt, "Presentation IPv4 selection")
	if !tt.HasText("10.99.0.9 (saved selection)") {
		t.Fatal("changing the draft hid the saved presentation IPv4")
	}
	click(t, tt, "Automatic · 192.168.1.10")
	if v.draft.Operator.Bind != "" || !tt.HasText(presentationAutomaticHint) {
		t.Fatal("Automatic did not clear the bind or explain the resolution")
	}
	click(t, tt, "Save settings")
	if len(saved) != 1 || saved[0].Operator.Bind != "" {
		t.Fatalf("Automatic was not saved as an empty bind: %+v", saved)
	}
	v.SetConfig(saved[0])
	v.Complete(ActionSave)

	for _, tc := range []struct {
		nics    []carside.NIC
		message string
	}{
		{append(nics, presentationNIC("Wi-Fi", "192.168.1.20/24")), presentationAmbiguous},
		{nics[:1], presentationNone},
	} {
		v.SetState(State{NICs: tc.nics})
		tt.Frame()
		if !tt.HasText(tc.message) || tt.HasText("Automatic · 192.168.1.10") {
			t.Fatalf("unresolved Automatic did not show %q", tc.message)
		}
	}
}

func TestAutomaticPresentationCanStartListening(t *testing.T) {
	cfg := operatorConfig()
	cfg.Operator.Bind = ""
	starts := 0
	v := New(cfg, Actions{Listen: func() { starts++ }})
	if v.page == settingsPage {
		t.Fatal("Automatic presentation was treated as missing settings")
	}
	tt := ui.NewTester(v.Render, 1080, 760)
	if !tt.HasText("Ready to start with saved settings.") {
		t.Fatal("Automatic presentation was listed as missing")
	}
	click(t, tt, "Start operator")
	if starts != 1 {
		t.Fatal("Start listening stayed disabled with Automatic presentation")
	}
}

func TestNumericCodeHintOnlyBeforeListening(t *testing.T) {
	v := New(operatorConfig(), Actions{IssueNumericCode: func() {}})
	tt := ui.NewTester(v.Render, 1080, 760)
	hint := "Start listening first to generate a numeric code."
	if !tt.HasText(hint) {
		t.Fatal("idle operator did not explain the disabled numeric code")
	}
	for _, phase := range []app.Phase{app.PhaseStarting, app.PhaseListening} {
		v.SetState(State{Running: true, Runtime: app.Snapshot{Phase: phase}, NumericCode: pairing.Status{Address: "operator.example:47000"}})
		tt.Frame()
		if tt.HasText(hint) {
			t.Fatalf("numeric hint shown while running in %s", phase)
		}
	}
}

func TestPresentationCheckShowsResolvedAddressOnlyLocally(t *testing.T) {
	copied := ""
	v := New(operatorConfig(), Actions{Copy: func(s string) { copied = s }})
	v.page = checksPage
	now := time.Now()
	v.SetState(State{Checkup: checkup.Report{StartedAt: now, FinishedAt: now, Complete: true,
		Findings:     []checkup.Finding{{ID: "presentation_adapter", Status: checkup.Pass, Code: "presentation_automatic"}},
		Presentation: netip.MustParseAddr("192.168.1.10")}})
	tt := ui.NewTester(v.Render, 900, 1000)
	if !tt.HasText(presentationAutomaticHint) || !tt.HasText("192.168.1.10") {
		t.Fatal("Automatic check did not show its resolved address")
	}
	click(t, tt, "Copy connection check report")
	if !strings.Contains(copied, "presentation_automatic") || strings.Contains(copied, "192.168.1.10") {
		t.Fatalf("copied report: %s", copied)
	}
	for _, code := range []string{"presentation_ambiguous", "presentation_none"} {
		if hint := checkHint(code, settings.RoleOperator); hint == checkHint("unknown", settings.RoleOperator) || !strings.Contains(hint, "in Settings") {
			t.Errorf("%s hint: %q", code, hint)
		}
	}
}

func TestPresentationMessagesAreLocalized(t *testing.T) {
	for _, tag := range []string{"zh-Hans", "zh-Hant"} {
		for _, source := range []string{presentationAutomaticHint, presentationNone, presentationAmbiguous} {
			if locales.Text(tag, source) == source {
				t.Errorf("untranslated %s: %s", tag, source)
			}
		}
	}
}
