package link

import (
	"encoding/base64"
	"encoding/json"
	"reflect"
	"testing"
)

// A typical VLESS+WS+TLS link; output must match what NekoRay builds.
const sample = "vless://11111111-2222-4333-8444-555555555555@example.com:443?security=tls&sni=cdn.example.net&allowInsecure=1&fp=chrome&type=ws&path=/vws/&host=cdn.example.net&encryption=none#Demo::server"

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func eqJSON(t *testing.T, got, want any) {
	t.Helper()
	var g, w any
	json.Unmarshal([]byte(asJSON(t, got)), &g)
	json.Unmarshal([]byte(asJSON(t, want)), &w)
	if !reflect.DeepEqual(g, w) {
		t.Fatalf("mismatch\n got: %s\nwant: %s", asJSON(t, got), asJSON(t, want))
	}
}

func TestSampleVLESS(t *testing.T) {
	s, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "Demo::server" || s.Host != "example.com" || s.Port != 443 || s.Type != "vless" {
		t.Fatalf("bad header fields: %+v", s)
	}
	eqJSON(t, s.Outbound, map[string]any{
		"type":            "vless",
		"server":          "example.com",
		"server_port":     443,
		"uuid":            "11111111-2222-4333-8444-555555555555",
		"packet_encoding": "xudp",
		"tls": map[string]any{
			"enabled":     true,
			"server_name": "cdn.example.net",
			"insecure":    true,
			"utls":        map[string]any{"enabled": true, "fingerprint": "chrome"},
		},
		"transport": map[string]any{
			"type":    "ws",
			"path":    "/vws/",
			"headers": map[string]any{"Host": "cdn.example.net"},
		},
	})
}

func TestVLESSRealityGRPC(t *testing.T) {
	s, err := Parse("vless://id@1.2.3.4:8443?security=reality&pbk=PUB&sid=ab&sni=www.microsoft.com&type=grpc&serviceName=svc&flow=xtls-rprx-vision#r")
	if err != nil {
		t.Fatal(err)
	}
	tl := s.Outbound["tls"].(map[string]any)
	if tl["reality"].(map[string]any)["public_key"] != "PUB" || tl["utls"].(map[string]any)["fingerprint"] != "chrome" {
		t.Fatalf("reality: %s", asJSON(t, tl))
	}
	if s.Outbound["transport"].(map[string]any)["service_name"] != "svc" || s.Outbound["flow"] != "xtls-rprx-vision" {
		t.Fatalf("grpc/flow: %s", asJSON(t, s.Outbound))
	}
}

func TestWSEarlyData(t *testing.T) {
	s, err := Parse("vless://id@h:443?security=tls&type=ws&path=%2Fws%3Fed%3D2048#x")
	if err != nil {
		t.Fatal(err)
	}
	tr := s.Outbound["transport"].(map[string]any)
	if tr["path"] != "/ws" || tr["max_early_data"] != 2048 {
		t.Fatalf("early data: %s", asJSON(t, tr))
	}
}

func TestVMess(t *testing.T) {
	j := `{"v":"2","ps":"vm","add":"a.com","port":"443","id":"uuid","aid":0,"scy":"auto","net":"ws","type":"none","host":"h.com","path":"/p","tls":"tls","sni":"s.com"}`
	s, err := Parse("vmess://" + base64.StdEncoding.EncodeToString([]byte(j)))
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "vm" || s.Port != 443 || s.Outbound["tls"].(map[string]any)["server_name"] != "s.com" ||
		s.Outbound["transport"].(map[string]any)["headers"].(map[string]any)["Host"] != "h.com" {
		t.Fatalf("vmess: %s", asJSON(t, s.Outbound))
	}
}

func TestTrojanDefaultsToTLS(t *testing.T) {
	s, err := Parse("trojan://pa%40ss@t.com:443#tro")
	if err != nil {
		t.Fatal(err)
	}
	if s.Outbound["password"] != "pa@ss" || s.Outbound["tls"].(map[string]any)["server_name"] != "t.com" {
		t.Fatalf("trojan: %s", asJSON(t, s.Outbound))
	}
}

func TestShadowsocksForms(t *testing.T) {
	ui := base64.RawURLEncoding.EncodeToString([]byte("aes-256-gcm:secret"))
	sip002, err := Parse("ss://" + ui + "@s.com:8388#one")
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := Parse("ss://" + base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:secret@s.com:8388")) + "#two")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Parse("ss://2022-blake3-aes-128-gcm:a%2Bb@s.com:8388#three")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []Server{sip002, legacy} {
		if s.Outbound["method"] != "aes-256-gcm" || s.Outbound["password"] != "secret" || s.Port != 8388 {
			t.Fatalf("ss: %s", asJSON(t, s.Outbound))
		}
	}
	if plain.Outbound["password"] != "a+b" {
		t.Fatalf("ss plain: %s", asJSON(t, plain.Outbound))
	}
}

func TestHysteria2MultiPort(t *testing.T) {
	s, err := Parse("hy2://pass@h.com:443,20000-30000?obfs=salamander&obfs-password=o&insecure=1&sni=x.com#hy")
	if err != nil {
		t.Fatal(err)
	}
	eqJSON(t, s.Outbound["server_ports"], []string{"443:443", "20000:30000"})
	if s.Port != 443 || s.Outbound["obfs"].(map[string]any)["type"] != "salamander" ||
		s.Outbound["tls"].(map[string]any)["insecure"] != true {
		t.Fatalf("hy2: %s", asJSON(t, s.Outbound))
	}
}

func TestTUIC(t *testing.T) {
	s, err := Parse("tuic://uuid:pw@[2001:db8::1]:443?congestion_control=bbr&alpn=h3&allow_insecure=1#t")
	if err != nil {
		t.Fatal(err)
	}
	if s.Host != "2001:db8::1" || s.Outbound["password"] != "pw" || s.Outbound["congestion_control"] != "bbr" {
		t.Fatalf("tuic: %s", asJSON(t, s.Outbound))
	}
}

func TestExtractLinks(t *testing.T) {
	got := ExtractLinks("junk\n" + sample + "\r\n  trojan://p@h:1#a  http://nope")
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
}

func TestRejects(t *testing.T) {
	for _, l := range []string{"vless://id@h?type=kcp", "http://x", "vmess://notbase64!!", "vless://id@:443"} {
		if _, err := Parse(l); err == nil {
			t.Errorf("expected error for %s", l)
		}
	}
}
