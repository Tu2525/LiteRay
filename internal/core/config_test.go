package core

import (
	"encoding/json"
	"strings"
	"testing"

	"literay/internal/link"
	"literay/internal/store"
)

const sample = "vless://11111111-2222-4333-8444-555555555555@example.com:443?security=tls&sni=cdn.example.net&allowInsecure=1&fp=chrome&type=ws&path=/vws/&host=cdn.example.net&encryption=none#Demo::server"

func cfgWithApps(mode string) store.Config {
	c := *store.Defaults()
	c.Mode = mode
	c.Apps = []store.App{
		{Exe: "chrome.exe", Path: `C:\Program Files\Google\Chrome\Application\chrome.exe`},
		{Exe: "steam.exe", Path: `C:\Steam\steam.exe`, MatchPath: true},
	}
	return c
}

// sing-box itself must accept every config we generate.
func TestBuildValidates(t *testing.T) {
	srv, err := link.Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{store.ModeBypass, store.ModeProxyOnly} {
		for _, stack := range []string{"mixed", "system", "gvisor"} {
			c := cfgWithApps(mode)
			c.Stack = stack
			m, err := Build(c, srv, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if err := Check(m); err != nil {
				b, _ := json.MarshalIndent(m, "", " ")
				t.Fatalf("%s/%s rejected: %v\n%s", mode, stack, err, b)
			}
		}
	}
}

func TestEveryProtocolValidates(t *testing.T) {
	links := []string{
		sample,
		"vless://id@1.2.3.4:8443?security=reality&pbk=Cj0XsQ6X3FJ7XHiEnMRbGngq7_VcS9U9C3wN6E3x2W8&sid=ab&sni=www.microsoft.com&type=grpc&serviceName=svc&flow=xtls-rprx-vision#r",
		"vmess://eyJ2IjoiMiIsInBzIjoidm0iLCJhZGQiOiJhLmNvbSIsInBvcnQiOiI0NDMiLCJpZCI6IjQzMjgyNDhmLTZiNzItNDU2NC1iNTU5LTAwOTcxZGViMzk4ZiIsImFpZCI6MCwibmV0Ijoid3MiLCJwYXRoIjoiL3AiLCJ0bHMiOiJ0bHMifQ",
		"trojan://pass@t.com:443?type=httpupgrade&path=/up#tro",
		"ss://YWVzLTI1Ni1nY206c2VjcmV0@s.com:8388#ss",
		"hy2://pass@h.com:443,20000-30000?obfs=salamander&obfs-password=o&insecure=1#hy",
		"tuic://11111111-2222-4333-8444-555555555555:pw@h.com:443?congestion_control=bbr#t",
	}
	var servers []link.Server
	for _, l := range links {
		s, err := link.Parse(l)
		if err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		servers = append(servers, s)
		m, err := Build(*store.Defaults(), s, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := Check(m); err != nil {
			t.Fatalf("%s rejected: %v", s.Type, err)
		}
	}
	m, err := BuildTest(*store.Defaults(), servers, "Ethernet")
	if err != nil {
		t.Fatal(err)
	}
	if err := Check(m); err != nil {
		t.Fatalf("test config rejected: %v", err)
	}
}

func TestRoutingRules(t *testing.T) {
	srv, _ := link.Parse(sample)
	m, _ := Build(cfgWithApps(store.ModeBypass), srv, "")
	b, _ := json.Marshal(m["route"])
	s := string(b)
	if !strings.Contains(s, `"final":"proxy"`) || !strings.Contains(s, `{"outbound":"direct","process_name":["chrome.exe"]}`) ||
		!strings.Contains(s, `{"outbound":"direct","process_path":[`) {
		t.Fatalf("bypass rules: %s", s)
	}
	m, _ = Build(cfgWithApps(store.ModeProxyOnly), srv, "")
	b, _ = json.Marshal(m["route"])
	s = string(b)
	if !strings.Contains(s, `"final":"direct"`) || !strings.Contains(s, `{"outbound":"proxy","process_name":["chrome.exe"]}`) {
		t.Fatalf("proxy-only rules: %s", s)
	}
}

func TestDNSServerSpecs(t *testing.T) {
	for spec, typ := range map[string]string{
		"https://1.1.1.1/dns-query": "https", "tls://dns.google": "tls", "8.8.8.8": "udp", "tcp://1.1.1.1:53": "tcp", "local": "local",
	} {
		s, err := dnsServer(spec, "x")
		if err != nil || s["type"] != typ {
			t.Errorf("%s -> %v %v", spec, s, err)
		}
	}
}

func TestBypassSites(t *testing.T) {
	got := strings.Join(ParseSites("https://www.Example.com/a/b, bank.eg;*.foo.net:8443 bank.eg"), " ")
	if got != "example.com bank.eg foo.net" {
		t.Fatalf("ParseSites: %q", got)
	}
	srv, _ := link.Parse(sample)
	c := cfgWithApps(store.ModeProxyOnly)
	c.BypassSites = []string{"example.com"}
	m, err := Build(c, srv, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := Check(m); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(m)
	if !strings.Contains(string(b), `{"domain_suffix":["example.com"],"outbound":"direct"}`) {
		t.Fatalf("no site rule: %s", b)
	}
}
