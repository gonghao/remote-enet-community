package app

import (
	"errors"
	"net/netip"

	"remote-enet/internal/carside"
)

var (
	// ErrPresentationNone means Automatic found no LAN IPv4 to present on.
	ErrPresentationNone = errors.New("app: no LAN IPv4 address for automatic presentation")
	// ErrPresentationAmbiguous requires an explicit presentation IPv4 rather
	// than an arbitrary choice between several LAN addresses.
	ErrPresentationAmbiguous = errors.New("app: several LAN IPv4 addresses for automatic presentation")
)

// Special-purpose ranges are never a diagnostic LAN. tunadapter.OpenAuto takes
// its local address from them, and proxy TUNs commonly use 198.18.0.0/15.
var nonLANPrefixes = []netip.Prefix{
	netip.MustParsePrefix("198.18.0.0/15"),   // RFC 2544 benchmarking
	netip.MustParsePrefix("192.0.2.0/24"),    // RFC 5737 TEST-NET-1
	netip.MustParsePrefix("198.51.100.0/24"), // RFC 5737 TEST-NET-2
	netip.MustParsePrefix("203.0.113.0/24"),  // RFC 5737 TEST-NET-3
}

// AutoPresentation resolves an empty presentation IPv4 ("Automatic") against
// one interface enumeration. A candidate is a unicast IPv4 that is neither
// loopback nor link-local, sits in a broadcast-capable subnet (prefix /30 or
// shorter, which excludes this application's /32 TUN adapters and other
// point-to-point tunnels) and is outside nonLANPrefixes. Exactly one distinct
// candidate address is required; loopback and link-local remain selectable
// explicitly but are never chosen automatically.
func AutoPresentation(nics []carside.NIC) (carside.NIC, error) {
	var found carside.NIC
	for _, nic := range nics {
		if !presentationCandidate(nic) || found.Address == nic.Address {
			continue
		}
		if found.Address.IsValid() {
			return carside.NIC{}, ErrPresentationAmbiguous
		}
		found = nic
	}
	if !found.Address.IsValid() {
		return carside.NIC{}, ErrPresentationNone
	}
	return found, nil
}

func presentationCandidate(nic carside.NIC) bool {
	addr := nic.Address
	if !addr.Is4() || !addr.IsGlobalUnicast() || addr.IsLinkLocalUnicast() || addr.IsLoopback() {
		return false
	}
	if !nic.Prefix.IsValid() || nic.Prefix.Bits() > 30 || !nic.Prefix.Contains(addr) {
		return false
	}
	for _, p := range nonLANPrefixes {
		if p.Contains(addr) {
			return false
		}
	}
	return true
}
