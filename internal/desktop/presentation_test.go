package desktop

import (
	"context"
	"errors"
	"net/netip"
	"testing"

	"remote-enet/internal/app"
	"remote-enet/internal/carside"
	"remote-enet/internal/locales"
)

func presentationNIC(name, prefix string) carside.NIC {
	p := netip.MustParsePrefix(prefix)
	return carside.NIC{Name: name, Address: p.Addr(), Prefix: p.Masked()}
}

func TestAutomaticPresentationResolvesAtStart(t *testing.T) {
	lan, wifi, loopback := presentationNIC("Ethernet", "192.168.1.10/24"), presentationNIC("Wi-Fi", "192.168.1.20/24"), presentationNIC("lo", "127.0.0.1/8")
	enumerationFailed := errors.New("enumeration failed")
	for _, tc := range []struct {
		name, bind string
		nics       []carside.NIC
		nicErr     error
		want       string
		err        error
		message    string
	}{
		{name: "single LAN", nics: []carside.NIC{loopback, lan}, want: "192.168.1.10"},
		{name: "ambiguous", nics: []carside.NIC{lan, wifi}, err: app.ErrPresentationAmbiguous, message: msgPresentationAmbiguous},
		{name: "none", nics: []carside.NIC{loopback}, err: app.ErrPresentationNone, message: msgPresentationNone},
		{name: "enumeration failure", nicErr: enumerationFailed, err: enumerationFailed, message: "Network interfaces could not be read. Retry after checking system network settings."},
		{name: "explicit bind skips enumeration", bind: "127.0.0.1", nicErr: enumerationFailed, want: "127.0.0.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := operatorSettings()
			cfg.Operator.Bind = tc.bind
			f := newRuntime()
			enumerations := 0
			c := testController(t, cfg, func(d *dependencies) {
				d.interfaces = func(context.Context) ([]carside.NIC, error) { enumerations++; return tc.nics, tc.nicErr }
				d.newRuntime = func() appRuntime {
					if tc.want == "" {
						t.Error("unresolved presentation allocated a runtime")
					}
					return f
				}
			})
			err := c.StartOperator(t.Context())
			if wantEnumerations := map[bool]int{true: 1, false: 0}[tc.bind == ""]; enumerations != wantEnumerations {
				t.Fatalf("enumerated %d times, want %d", enumerations, wantEnumerations)
			}
			if tc.want == "" {
				if s := c.Snapshot(); !errors.Is(err, tc.err) || s.Running || s.Error != tc.message {
					t.Fatalf("start = %v, state %+v", err, s)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if call := await(t, f.started); call.operator.Bind.String() != tc.want {
				t.Fatalf("presenter bind %s, want %s", call.operator.Bind, tc.want)
			}
			if s := c.Snapshot(); tc.bind == "" && len(s.NICs) != len(tc.nics) {
				t.Fatalf("start did not publish its fresh enumeration: %+v", s.NICs)
			}
		})
	}
}

func TestPresentationStartMessagesAreLocalized(t *testing.T) {
	for _, tag := range []string{"zh-Hans", "zh-Hant"} {
		for _, source := range []string{msgPresentationNone, msgPresentationAmbiguous} {
			if locales.Text(tag, source) == source {
				t.Errorf("untranslated %s: %s", tag, source)
			}
		}
	}
}
