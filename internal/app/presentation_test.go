package app

import (
	"errors"
	"net/netip"
	"testing"

	"remote-enet/internal/carside"
)

func presentationNIC(name, prefix string) carside.NIC {
	p := netip.MustParsePrefix(prefix)
	return carside.NIC{Name: name, Address: p.Addr(), Prefix: p.Masked()}
}

func TestAutoPresentation(t *testing.T) {
	lan := presentationNIC("Ethernet", "192.168.1.10/24")
	for _, tc := range []struct {
		name string
		nics []carside.NIC
		want netip.Addr
		err  error
	}{
		{"single LAN", []carside.NIC{lan}, lan.Address, nil},
		{"LAN and loopback", []carside.NIC{presentationNIC("lo", "127.0.0.1/8"), lan}, lan.Address, nil},
		{"LAN and link-local", []carside.NIC{presentationNIC("USB", "169.254.20.1/16"), lan}, lan.Address, nil},
		{"LAN and own TUN", []carside.NIC{lan, presentationNIC("enet1a2b-c3", "198.18.0.1/32"), presentationNIC("utun4", "192.0.2.1/32")}, lan.Address, nil},
		{"LAN and point-to-point VPN", []carside.NIC{lan, presentationNIC("wg0", "10.99.0.3/32"), presentationNIC("ppp0", "10.99.0.2/31")}, lan.Address, nil},
		{"LAN and proxy TUN subnet", []carside.NIC{lan, presentationNIC("utun9", "198.18.0.1/16")}, lan.Address, nil},
		{"same address twice", []carside.NIC{lan, {Name: "Ethernet 2", Address: lan.Address, Prefix: lan.Prefix}}, lan.Address, nil},
		{"two LANs", []carside.NIC{lan, presentationNIC("Wi-Fi", "192.168.1.20/24")}, netip.Addr{}, ErrPresentationAmbiguous},
		{"loopback and link-local only", []carside.NIC{presentationNIC("lo", "127.0.0.1/8"), presentationNIC("USB", "169.254.20.1/16")}, netip.Addr{}, ErrPresentationNone},
		{"none", nil, netip.Addr{}, ErrPresentationNone},
		{"missing prefix", []carside.NIC{{Name: "Ethernet", Address: lan.Address}}, netip.Addr{}, ErrPresentationNone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AutoPresentation(tc.nics)
			if !errors.Is(err, tc.err) || got.Address != tc.want {
				t.Fatalf("AutoPresentation = %v, %v; want %v, %v", got.Address, err, tc.want, tc.err)
			}
		})
	}
}
