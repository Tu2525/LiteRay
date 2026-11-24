package link

// Fields is a share link split into editable form fields, and back.
// Decode then Encode keeps anything it doesn't show (unknown query
// parameters, unknown vmess JSON keys), so editing one field never drops
// the rest of the link.

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

type Fields struct {
	Scheme  string // vless, vmess, trojan, ss, hysteria2, tuic
	Name    string
	Address string
	Port    string // kept as text: hysteria2 allows "443,20000-30000"

	// credentials
	UUID     string // vless, vmess, tuic
	Password string // trojan, ss, hysteria2, tuic
	Method   string // ss cipher
	Flow     string // vless
	VMessSec string // vmess "scy"
	AlterID  string // vmess "aid"
	Plugin   string // ss "plugin" (name;opts)

	// transport (vless, vmess, trojan)
	Network     string // tcp, ws, grpc, http, httpupgrade, quic
	HeaderType  string // tcp: none/http
	Host        string
	Path        string
	EarlyData   string // ws: the ?ed= part of the path
	ServiceName string // grpc

	// TLS
	Security    string // none, tls, reality (hysteria2/tuic: always tls)
	SNI         string
	ALPN        string
	Fingerprint string
	Insecure    bool
	PublicKey   string // reality pbk
	ShortID     string // reality sid

	// hysteria2 / tuic
	Obfs, ObfsPassword string
	MPort              string
	Congestion         string
	UDPRelay           string
	DisableSNI         bool

	extra url.Values     // query params we don't show
	vmess map[string]any // original vmess JSON (unknown keys kept)
}

// Decode splits a share link into fields.
func Decode(raw string) (Fields, error) {
	raw = strings.TrimSpace(raw)
	i := strings.Index(raw, "://")
	if i < 0 {
		return Fields{}, errors.New("not a share link")
	}
	scheme := strings.ToLower(raw[:i])
	switch scheme {
	case "vmess":
		return decodeVMess(raw)
	case "ss":
		return decodeSS(raw)
	case "hy2":
		scheme = "hysteria2"
	case "vless", "trojan", "hysteria2", "tuic":
	default:
		return Fields{}, errors.New("unsupported scheme " + raw[:i])
	}
	u, err := splitURI(raw)
	if err != nil {
		return Fields{}, err
	}
	f := Fields{Scheme: scheme, Name: u.name, Address: u.host, Port: u.port}
	q := u.query
	take := func(keys ...string) string {
		v := ""
		for _, k := range keys {
			if v == "" {
				v = q.Get(k)
			}
			q.Del(k)
		}
		return v
	}
	user := unescape(u.user)
	switch scheme {
	case "vless":
		f.UUID = user
		f.Flow = take("flow")
	case "trojan":
		f.Password = user
	case "hysteria2":
		f.Password = user
		f.Obfs = take("obfs")
		f.ObfsPassword = take("obfs-password")
		f.MPort = take("mport")
	case "tuic":
		f.UUID, f.Password, _ = strings.Cut(user, ":")
		f.Congestion = take("congestion_control")
		f.UDPRelay = take("udp_relay_mode")
		f.DisableSNI = truthy(take("disable_sni"))
	}
	if scheme == "vless" || scheme == "trojan" {
		f.Network = take("type")
		f.HeaderType = take("headerType")
		f.Host = take("host")
		f.Path, f.EarlyData = splitED(take("path"))
		f.ServiceName = take("serviceName")
		f.Security = take("security")
		f.Fingerprint = take("fp")
		f.PublicKey = take("pbk")
		f.ShortID = take("sid")
		if f.Security == "" && scheme == "trojan" {
			f.Security = "tls"
		}
	} else {
		f.Security = "tls"
	}
	f.SNI = take("sni", "peer")
	f.ALPN = take("alpn")
	f.Insecure = truthy(take("allowInsecure", "insecure", "allow_insecure"))
	if f.Network == "" {
		f.Network = "tcp"
	}
	if f.Security == "" {
		f.Security = "none"
	}
	f.extra = q
	return f, nil
}

// splitED splits Xray's ws early-data suffix: "/path?ed=2048".
func splitED(path string) (string, string) {
	p, rest, ok := strings.Cut(path, "?")
	if !ok {
		return path, ""
	}
	v, err := url.ParseQuery(rest)
	if err != nil || v.Get("ed") == "" || len(v) != 1 {
		return path, ""
	}
	return p, v.Get("ed")
}

func joinED(path, ed string) string {
	if n, err := strconv.Atoi(strings.TrimSpace(ed)); err == nil && n > 0 {
		return path + "?ed=" + strconv.Itoa(n)
	}
	return path
}

func hostPort(host, port string) string {
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	if port == "" {
		return host
	}
	return host + ":" + port
}

// Encode builds the share link back from the fields.
func (f Fields) Encode() string {
	switch f.Scheme {
	case "vmess":
		return f.encodeVMess()
	case "ss":
		return f.encodeSS()
	}
	q := url.Values{}
	for k, v := range f.extra {
		q[k] = append([]string(nil), v...)
	}
	set := func(k, v string) {
		if v = strings.TrimSpace(v); v != "" {
			q.Set(k, v)
		}
	}
	user := ""
	switch f.Scheme {
	case "vless":
		user = f.UUID
		set("flow", f.Flow)
	case "trojan":
		user = f.Password
	case "hysteria2":
		user = f.Password
		if f.Obfs != "" && f.Obfs != "none" {
			set("obfs", f.Obfs)
			set("obfs-password", f.ObfsPassword)
		}
		set("mport", f.MPort)
	case "tuic":
		user = f.UUID + ":" + f.Password
		set("congestion_control", f.Congestion)
		set("udp_relay_mode", f.UDPRelay)
		if f.DisableSNI {
			q.Set("disable_sni", "1")
		}
	}
	if f.Scheme == "vless" || f.Scheme == "trojan" {
		set("type", f.Network)
		set("security", f.Security)
		if f.Network == "tcp" {
			if f.HeaderType == "http" {
				set("headerType", "http")
				set("host", f.Host)
				set("path", f.Path)
			}
		} else {
			set("host", f.Host)
			switch f.Network {
			case "grpc":
				set("serviceName", f.ServiceName)
			case "ws":
				set("path", joinED(f.Path, f.EarlyData))
			default:
				set("path", f.Path)
			}
		}
		if f.Security != "none" {
			set("fp", f.Fingerprint)
		}
		if f.Security == "reality" {
			set("pbk", f.PublicKey)
			set("sid", f.ShortID)
		}
	}
	if f.Security != "none" {
		set("sni", f.SNI)
		set("alpn", f.ALPN)
		if f.Insecure {
			q.Set("allowInsecure", "1")
		}
	}
	s := f.Scheme + "://" + url.PathEscape(user) + "@" + hostPort(strings.TrimSpace(f.Address), strings.TrimSpace(f.Port))
	if len(q) > 0 {
		s += "?" + q.Encode()
	}
	if f.Name != "" {
		s += "#" + url.PathEscape(f.Name)
	}
	return s
}

// ---------- vmess (base64 JSON) ----------

func decodeVMess(raw string) (Fields, error) {
	body := raw[strings.Index(raw, "://")+3:]
	if i := strings.Index(body, "#"); i >= 0 {
		body = body[:i]
	}
	data, err := b64(body)
	if err != nil {
		return Fields{}, errors.New("vmess link is not base64 JSON")
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return Fields{}, errors.New("vmess link is not base64 JSON")
	}
	str := func(k string) string {
		switch v := m[k].(type) {
		case string:
			return strings.TrimSpace(v)
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		case bool:
			if v {
				return "1"
			}
		}
		return ""
	}
	f := Fields{
		Scheme: "vmess", Name: str("ps"), Address: str("add"), Port: str("port"),
		UUID: str("id"), AlterID: str("aid"), VMessSec: str("scy"),
		Network: str("net"), HeaderType: str("type"), Host: str("host"),
		Security: str("tls"), SNI: str("sni"), ALPN: str("alpn"), Fingerprint: str("fp"),
		Insecure: truthy(str("allowInsecure")), PublicKey: str("pbk"), ShortID: str("sid"),
		vmess: m,
	}
	path := str("path")
	if f.Network == "grpc" {
		f.ServiceName = path
	} else {
		f.Path, f.EarlyData = splitED(path)
	}
	if f.Network == "" {
		f.Network = "tcp"
	}
	if f.Security == "" {
		f.Security = "none"
	}
	if f.VMessSec == "" {
		f.VMessSec = "auto"
	}
	if f.AlterID == "" {
		f.AlterID = "0"
	}
	return f, nil
}

func (f Fields) encodeVMess() string {
	m := map[string]any{}
	for k, v := range f.vmess {
		m[k] = v
	}
	put := func(k, v string) {
		if v = strings.TrimSpace(v); v != "" {
			m[k] = v
		} else {
			delete(m, k)
		}
	}
	if _, ok := m["v"]; !ok {
		m["v"] = "2"
	}
	put("ps", f.Name)
	put("add", f.Address)
	put("port", f.Port)
	put("id", f.UUID)
	put("aid", f.AlterID)
	put("scy", f.VMessSec)
	put("net", f.Network)
	ht := f.HeaderType
	if f.Network != "tcp" {
		ht = ""
	}
	put("type", ht)
	put("host", f.Host)
	if f.Network == "grpc" {
		put("path", f.ServiceName)
	} else {
		put("path", joinED(f.Path, f.EarlyData))
	}
	sec := f.Security
	if sec == "none" {
		sec = ""
	}
	put("tls", sec)
	tlsOn := sec != ""
	pick := func(v string) string {
		if tlsOn {
			return v
		}
		return ""
	}
	put("sni", pick(f.SNI))
	put("alpn", pick(f.ALPN))
	put("fp", pick(f.Fingerprint))
	put("pbk", pick(f.PublicKey))
	put("sid", pick(f.ShortID))
	if f.Insecure && tlsOn {
		m["allowInsecure"] = "1"
	} else {
		delete(m, "allowInsecure")
	}
	b, _ := json.Marshal(m)
	return "vmess://" + base64.StdEncoding.EncodeToString(b)
}

// ---------- shadowsocks ----------

func decodeSS(raw string) (Fields, error) {
	s, err := parseSS(raw)
	if err != nil {
		return Fields{}, err
	}
	ob := s.Outbound
	f := Fields{Scheme: "ss", Name: s.Name, Address: s.Host, Port: strconv.Itoa(s.Port), Security: "none", Network: "tcp"}
	f.Method, _ = ob["method"].(string)
	f.Password, _ = ob["password"].(string)
	// plugin as it appeared in the link (parseSS renames simple-obfs)
	body := raw[strings.Index(raw, "://")+3:]
	if i := strings.Index(body, "#"); i >= 0 {
		body = body[:i]
	}
	if i := strings.Index(body, "?"); i >= 0 {
		q := lenientQuery(body[i+1:])
		f.Plugin = q.Get("plugin")
		q.Del("plugin")
		f.extra = q
	}
	// parseSS falls back to host:port as the name; keep it empty instead
	if s.Name == hostPort(s.Host, f.Port) && !strings.Contains(raw, "#") {
		f.Name = ""
	}
	return f, nil
}

func (f Fields) encodeSS() string {
	var user string
	if strings.HasPrefix(f.Method, "2022-") {
		user = url.PathEscape(f.Method) + ":" + url.PathEscape(f.Password)
	} else {
		user = base64.RawURLEncoding.EncodeToString([]byte(f.Method + ":" + f.Password))
	}
	q := url.Values{}
	for k, v := range f.extra {
		q[k] = append([]string(nil), v...)
	}
	if p := strings.TrimSpace(f.Plugin); p != "" {
		q.Set("plugin", p)
	}
	s := "ss://" + user + "@" + hostPort(strings.TrimSpace(f.Address), strings.TrimSpace(f.Port))
	if len(q) > 0 {
		s += "?" + q.Encode()
	}
	if f.Name != "" {
		s += "#" + url.PathEscape(f.Name)
	}
	return s
}
