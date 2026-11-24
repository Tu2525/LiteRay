package link

import (
	"encoding/base64"
	"testing"
)

var roundTripLinks = []string{
	sample,
	"vless://id@1.2.3.4:8443?security=reality&pbk=PUB&sid=ab&sni=www.microsoft.com&type=grpc&serviceName=svc&flow=xtls-rprx-vision#r",
	"vless://id@h:443?security=tls&type=ws&path=%2Fws%3Fed%3D2048#x",
	"vmess://" + base64.StdEncoding.EncodeToString([]byte(`{"v":"2","ps":"vm","add":"a.com","port":"443","id":"uuid","aid":0,"scy":"auto","net":"ws","type":"none","host":"h.com","path":"/p","tls":"tls","sni":"s.com"}`)),
	"trojan://pa%40ss@t.com:443#tro",
	"ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-256-gcm:secret")) + "@s.com:8388#one",
	"ss://" + base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:secret@s.com:8388")) + "#two",
	"ss://2022-blake3-aes-128-gcm:a%2Bb@s.com:8388#three",
	"hy2://pass@h.com:443,20000-30000?obfs=salamander&obfs-password=o&insecure=1&sni=x.com#hy",
	"tuic://uuid:pw@[2001:db8::1]:443?congestion_control=bbr&alpn=h3&allow_insecure=1#t",
	"vless://id@h.com:443?type=tcp&headerType=http&host=a.com&path=%2Fx&security=none#tcp-http",
}

// Decode then Encode must connect exactly the same way.
func TestFieldsRoundTrip(t *testing.T) {
	for _, l := range roundTripLinks {
		want, err := Parse(l)
		if err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		f, err := Decode(l)
		if err != nil {
			t.Fatalf("decode %s: %v", l, err)
		}
		out := f.Encode()
		got, err := Parse(out)
		if err != nil {
			t.Fatalf("re-parse %s -> %s: %v", l, out, err)
		}
		if got.Name != want.Name {
			t.Fatalf("name %q != %q (%s)", got.Name, want.Name, out)
		}
		eqJSON(t, got.Outbound, want.Outbound)
	}
}

// Editing fields changes the outbound as expected.
func TestFieldsEdit(t *testing.T) {
	f, err := Decode(sample)
	if err != nil {
		t.Fatal(err)
	}
	if f.Network != "ws" || f.Security != "tls" || !f.Insecure || f.Fingerprint != "chrome" || f.Path != "/vws/" {
		t.Fatalf("decoded: %+v", f)
	}
	f.Port, f.Path, f.EarlyData, f.Insecure, f.Name = "8443", "/new", "2048", false, "Edited name"
	s, err := Parse(f.Encode())
	if err != nil {
		t.Fatal(err)
	}
	tr := s.Outbound["transport"].(map[string]any)
	tl := s.Outbound["tls"].(map[string]any)
	if s.Port != 8443 || tr["path"] != "/new" || tr["max_early_data"] != 2048 || tl["insecure"] != nil || s.Name != "Edited name" {
		t.Fatalf("edited: %+v", s)
	}
}
