package devnet

import (
	"net/netip"
	"slices"
	"testing"
)

const dnsStatusDisabledSample = `
=== 'Use Tailscale DNS' status ===

Tailscale DNS: disabled.

(Run 'tailscale set --accept-dns=true' to start sending DNS queries to the Tailscale DNS resolver)

=== MagicDNS configuration ===

MagicDNS: enabled tailnet-wide (suffix = tail.corp.example.com)

Resolvers (in preference order):
  (no resolvers configured, system default will be used: see 'System DNS configuration' below)

Split DNS Routes:
  - corp.example.com               -> 10.1.1.1
  - corp.internal                  -> 10.2.2.2, 10.2.2.3

Search Domains:
  - tail.corp.example.com
`

const dnsStatusEnabledSample = `
=== 'Use Tailscale DNS' status ===

Tailscale DNS: enabled.

=== MagicDNS configuration ===

MagicDNS: disabled

Split DNS Routes:
  (none)
`

func TestApplyDNSStatus(t *testing.T) {
	var ts Tailscale
	applyDNSStatus(&ts, dnsStatusDisabledSample)
	if !ts.DNSKnown || ts.AcceptDNS {
		t.Fatalf("DNSKnown=%v AcceptDNS=%v, want true false", ts.DNSKnown, ts.AcceptDNS)
	}
	if !ts.MagicDNS || ts.Suffix != "tail.corp.example.com" {
		t.Fatalf("MagicDNS=%v Suffix=%q", ts.MagicDNS, ts.Suffix)
	}
	want := []SplitDNS{
		{Domain: "corp.example.com", Servers: []string{"10.1.1.1"}},
		{Domain: "corp.internal", Servers: []string{"10.2.2.2", "10.2.2.3"}},
	}
	if len(ts.SplitDNS) != len(want) {
		t.Fatalf("SplitDNS=%+v, want %+v", ts.SplitDNS, want)
	}
	for i := range want {
		if ts.SplitDNS[i].Domain != want[i].Domain || !slices.Equal(ts.SplitDNS[i].Servers, want[i].Servers) {
			t.Errorf("%d: got %+v, want %+v", i, ts.SplitDNS[i], want[i])
		}
	}

	var ts2 Tailscale
	applyDNSStatus(&ts2, dnsStatusEnabledSample)
	if !ts2.DNSKnown || !ts2.AcceptDNS || ts2.MagicDNS || len(ts2.SplitDNS) != 0 {
		t.Fatalf("enabled sample: %+v", ts2)
	}
}

func TestCompileTailscaleSplitDNS(t *testing.T) {
	env := Env{
		Tailscale: Tailscale{
			Installed: true, State: "Running", Iface: "utun9",
			Suffix: "tail.corp.example.com", MagicDNS: true, DNSKnown: true, AcceptDNS: false,
			Subnets: []netip.Prefix{netip.MustParsePrefix("10.1.0.0/16")},
			SplitDNS: []SplitDNS{
				{Domain: "corp.example.com", Servers: []string{"10.1.1.1"}},
				{Domain: "public-split.example.org", Servers: []string{"8.8.8.8"}},
			},
		},
		// Even if scutil --dns also reports corp.example.com, it should not duplicate.
		Resolvers: []Resolver{
			{Domain: "corp.example.com", Servers: []string{magicResolver}, Iface: "utun9"},
		},
	}

	// Default (SplitDNSOff: false): Split DNS routes are generated automatically.
	o := Compile(Options{}, env)
	if !slices.Contains(o.Policy, Policy{"+.corp.example.com", "10.1.1.1#" + TailscaleOutbound}) {
		t.Errorf("missing subnet-bound split DNS policy: %+v", o.Policy)
	}
	if !slices.Contains(o.Policy, Policy{"+.public-split.example.org", "8.8.8.8"}) {
		t.Errorf("missing unbound split DNS policy: %+v", o.Policy)
	}
	if !slices.Contains(o.Policy, Policy{"+.tail.corp.example.com", magicResolver + "#" + TailscaleOutbound}) {
		t.Errorf("missing MagicDNS policy: %+v", o.Policy)
	}
	if !slices.Contains(o.FakeIPFilter, "+.corp.example.com") {
		t.Errorf("missing fake-ip-filter for corp.example.com: %v", o.FakeIPFilter)
	}
	// Do NOT force all corp.example.com traffic through Tailscale-net so public
	// subdomains (e.g. portal.corp.example.com) keep routing normally.
	if r, ok := o.Match("portal.corp.example.com"); ok {
		t.Errorf("portal.corp.example.com unexpectedly matched rule %+v", r)
	}
	// No duplicate policy from env.Resolvers for corp.example.com.
	count := 0
	for _, p := range o.Policy {
		if p.Pattern == "+.corp.example.com" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected 1 policy for +.corp.example.com, got %d: %+v", count, o.Policy)
	}

	// With SplitDNSOff: true, Tailscale Split DNS is not added automatically.
	envNoResolver := env
	envNoResolver.Resolvers = nil
	off := Compile(Options{SplitDNSOff: true}, envNoResolver)
	for _, p := range off.Policy {
		if p.Pattern == "+.corp.example.com" {
			t.Errorf("SplitDNSOff still added policy %+v", p)
		}
	}
	if slices.Contains(off.FakeIPFilter, "+.corp.example.com") {
		t.Errorf("SplitDNSOff still added fake-ip-filter: %v", off.FakeIPFilter)
	}
	if !slices.Contains(off.Policy, Policy{"+.tail.corp.example.com", magicResolver + "#" + TailscaleOutbound}) {
		t.Errorf("SplitDNSOff broke MagicDNS policy: %+v", off.Policy)
	}

	// When Tailscale stops (Iface == ""), Split DNS policy disappears cleanly.
	stopped := envNoResolver
	stopped.Tailscale.Iface = ""
	stopped.Tailscale.State = "Stopped"
	oStopped := Compile(Options{}, stopped)
	for _, p := range oStopped.Policy {
		if p.Pattern == "+.corp.example.com" {
			t.Errorf("stopped Tailscale still has split DNS policy: %+v", p)
		}
	}
}
