// Package link parses proxy share links (vless://, vmess://, trojan://, ss://,
// hysteria2://, tuic://) into sing-box outbound options.
package link

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Server is a parsed share link.
type Server struct {
	Name     string
	Type     string // sing-box outbound type
	Host     string
	Port     int
	Outbound map[string]any // sing-box outbound options, without "tag"
}

// Address returns host:port for display.
func (s Server) Address() string {
	if strings.Contains(s.Host, ":") {
		return "[" + s.Host + "]:" + strconv.Itoa(s.Port)
	}
	return s.Host + ":" + strconv.Itoa(s.Port)
}

// Parse parses a single share link.
func Parse(raw string) (Server, error) {
	raw = strings.TrimSpace(raw)
	i := strings.Index(raw, "://")
	if i < 0 {
		return Server{}, errors.New("not a share link")
	}
	switch strings.ToLower(raw[:i]) {
	case "vless":
		return parseVLESS(raw)
	case "vmess":
		return parseVMess(raw)
	case "trojan":
		return parseTrojan(raw)
	case "ss":
		return parseSS(raw)
	case "hysteria2", "hy2":
		return parseHysteria2(raw)
	case "tuic":
		return parseTUIC(raw)
	}
	return Server{}, fmt.Errorf("unsupported scheme %q", raw[:i])
}

// ExtractLinks finds every share link in a blob of text (one per line or
// whitespace separated). Unknown tokens are ignored.
func ExtractLinks(text string) []string {
	var out []string
	for _, f := range strings.Fields(text) {
		if i := strings.Index(f, "://"); i > 0 {
			switch strings.ToLower(f[:i]) {
			case "vless", "vmess", "trojan", "ss", "hysteria2", "hy2", "tuic":
				out = append(out, f)
			}
		}
	}
	return out
}

// uri is a tolerant URL split. net/url rejects things that appear in real
// links (multi-port "443,2000-3000", unescaped chars), so we split manually.
type uri struct {
	user  string // raw (still escaped) userinfo
	host  string
	port  string
	query url.Values
	name  string
}

func splitURI(raw string) (uri, error) {
	var u uri
	rest := raw[strings.Index(raw, "://")+3:]
	if i := strings.Index(rest, "#"); i >= 0 {
		u.name = unescape(rest[i+1:])
		rest = rest[:i]
	}
	if i := strings.Index(rest, "?"); i >= 0 {
		q, err := url.ParseQuery(rest[i+1:])
		if err != nil {
			// keep what parsed; bad pairs are dropped
			q = lenientQuery(rest[i+1:])
		}
		u.query = q
		rest = rest[:i]
	} else {
		u.query = url.Values{}
	}
	rest = strings.TrimSuffix(rest, "/")
	if i := strings.LastIndex(rest, "@"); i >= 0 {
		u.user = rest[:i]
		rest = rest[i+1:]
	}
	if strings.HasPrefix(rest, "[") {
		j := strings.Index(rest, "]")
		if j < 0 {
			return u, errors.New("bad IPv6 address")
		}
		u.host = rest[1:j]
		rest = rest[j+1:]
		if strings.HasPrefix(rest, ":") {
			u.port = rest[1:]
		}
	} else if i := strings.LastIndex(rest, ":"); i >= 0 {
		u.host, u.port = rest[:i], rest[i+1:]
	} else {
		u.host = rest
	}
	if u.host == "" {
		return u, errors.New("missing server address")
	}
	return u, nil
}

func lenientQuery(s string) url.Values {
	v := url.Values{}
	for _, kv := range strings.Split(s, "&") {
		k, val, _ := strings.Cut(kv, "=")
		v.Add(unescape(k), unescape(val))
	}
	return v
}

func unescape(s string) string {
	if r, err := url.PathUnescape(s); err == nil {
		return r
	}
	return s
}

func portOf(s string) (int, error) {
	// first number of "443" / "443,2000-3000" / "2000-3000"
	f := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '-' })
	if len(f) == 0 {
		return 0, errors.New("missing port")
	}
	p, err := strconv.Atoi(f[0])
	if err != nil || p <= 0 || p > 65535 {
		return 0, fmt.Errorf("bad port %q", s)
	}
	return p, nil
}

func truthy(s string) bool {
	s = strings.ToLower(s)
	return s == "1" || s == "true" || s == "yes"
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// tlsOpts builds sing-box TLS options from Xray-style query params.
func tlsOpts(q url.Values, security, host, fallbackSNI string) map[string]any {
	if security == "" || security == "none" {
		return nil
	}
	sni := q.Get("sni")
	if sni == "" {
		sni = q.Get("peer")
	}
	if sni == "" {
		sni = fallbackSNI
	}
	if sni == "" {
		sni = host
	}
	t := map[string]any{"enabled": true, "server_name": sni}
	if truthy(q.Get("allowInsecure")) || truthy(q.Get("insecure")) || truthy(q.Get("allow_insecure")) {
		t["insecure"] = true
	}
	if alpn := splitList(q.Get("alpn")); len(alpn) > 0 {
		t["alpn"] = alpn
	}
	fp := q.Get("fp")
	if security == "reality" {
		if fp == "" {
			fp = "chrome"
		}
		r := map[string]any{"enabled": true, "public_key": q.Get("pbk")}
		if sid := q.Get("sid"); sid != "" {
			r["short_id"] = sid
		}
		t["reality"] = r
	}
	if fp != "" && fp != "none" {
		t["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
	}
	return t
}

// transportOpts builds a sing-box V2Ray transport from Xray-style params.
// Returns nil for plain TCP.
func transportOpts(netType, host, path, serviceName, headerType string) (map[string]any, error) {
	switch strings.ToLower(netType) {
	case "", "tcp", "raw":
		if headerType == "http" {
			t := map[string]any{"type": "http", "method": "GET"}
			if h := splitList(host); len(h) > 0 {
				t["host"] = h
			}
			if path != "" {
				t["path"] = path
			}
			return t, nil
		}
		return nil, nil
	case "ws", "websocket":
		t := map[string]any{"type": "ws"}
		if path != "" {
			// Xray early-data: /path?ed=2048
			if p, q, ok := strings.Cut(path, "?"); ok {
				if v, err := url.ParseQuery(q); err == nil {
					if ed, err := strconv.Atoi(v.Get("ed")); err == nil && ed > 0 {
						t["max_early_data"] = ed
						t["early_data_header_name"] = "Sec-WebSocket-Protocol"
						path = p
					}
				}
			}
			t["path"] = path
		}
		if host != "" {
			t["headers"] = map[string]any{"Host": host}
		}
		return t, nil
	case "grpc":
		t := map[string]any{"type": "grpc"}
		if serviceName == "" {
			serviceName = path
		}
		if serviceName != "" {
			t["service_name"] = serviceName
		}
		return t, nil
	case "http", "h2":
		t := map[string]any{"type": "http"}
		if h := splitList(host); len(h) > 0 {
			t["host"] = h
		}
		if path != "" {
			t["path"] = path
		}
		return t, nil
	case "httpupgrade":
		t := map[string]any{"type": "httpupgrade"}
		if host != "" {
			t["host"] = host
		}
		if path != "" {
			t["path"] = path
		}
		return t, nil
	case "quic":
		return map[string]any{"type": "quic"}, nil
	}
	return nil, fmt.Errorf("transport %q is not supported by sing-box", netType)
}

func nameOr(name, host string, port int) string {
	if name != "" {
		return name
	}
	return host + ":" + strconv.Itoa(port)
}

func parseVLESS(raw string) (Server, error) {
	u, err := splitURI(raw)
	if err != nil {
		return Server{}, err
	}
	port, err := portOf(u.port)
	if err != nil {
		return Server{}, err
	}
	q := u.query
	ob := map[string]any{
		"type":            "vless",
		"server":          u.host,
		"server_port":     port,
		"uuid":            unescape(u.user),
		"packet_encoding": "xudp",
	}
	if flow := q.Get("flow"); flow != "" {
		ob["flow"] = flow
	}
	host := q.Get("host")
	if t := tlsOpts(q, q.Get("security"), u.host, host); t != nil {
		ob["tls"] = t
	}
	tr, err := transportOpts(q.Get("type"), host, q.Get("path"), q.Get("serviceName"), q.Get("headerType"))
	if err != nil {
		return Server{}, err
	}
	if tr != nil {
		ob["transport"] = tr
	}
	return Server{Name: nameOr(u.name, u.host, port), Type: "vless", Host: u.host, Port: port, Outbound: ob}, nil
}

func parseTrojan(raw string) (Server, error) {
	u, err := splitURI(raw)
	if err != nil {
		return Server{}, err
	}
	port, err := portOf(u.port)
	if err != nil {
		return Server{}, err
	}
	q := u.query
	ob := map[string]any{
		"type":        "trojan",
		"server":      u.host,
		"server_port": port,
		"password":    unescape(u.user),
	}
	security := q.Get("security")
	if security == "" {
		security = "tls" // trojan is TLS unless told otherwise
	}
	host := q.Get("host")
	if t := tlsOpts(q, security, u.host, host); t != nil {
		ob["tls"] = t
	}
	tr, err := transportOpts(q.Get("type"), host, q.Get("path"), q.Get("serviceName"), q.Get("headerType"))
	if err != nil {
		return Server{}, err
	}
	if tr != nil {
		ob["transport"] = tr
	}
	return Server{Name: nameOr(u.name, u.host, port), Type: "trojan", Host: u.host, Port: port, Outbound: ob}, nil
}

func b64(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, "=")
	if b, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawURLEncoding.DecodeString(s)
}

// DecodeBase64 decodes std or URL base64, padded or not.
func DecodeBase64(s string) ([]byte, error) { return b64(s) }

func parseVMess(raw string) (Server, error) {
	body := raw[strings.Index(raw, "://")+3:]
	if i := strings.Index(body, "#"); i >= 0 {
		body = body[:i]
	}
	data, err := b64(body)
	if err != nil {
		return Server{}, errors.New("vmess link is not base64 JSON")
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return Server{}, errors.New("vmess link is not base64 JSON")
	}
	str := func(k string) string {
		switch v := m[k].(type) {
		case string:
			return strings.TrimSpace(v)
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		}
		return ""
	}
	host := str("add")
	port, err := portOf(str("port"))
	if err != nil {
		return Server{}, err
	}
	aid, _ := strconv.Atoi(str("aid"))
	sec := str("scy")
	if sec == "" {
		sec = "auto"
	}
	ob := map[string]any{
		"type":        "vmess",
		"server":      host,
		"server_port": port,
		"uuid":        str("id"),
		"security":    sec,
		"alter_id":    aid,
	}
	q := url.Values{}
	q.Set("sni", str("sni"))
	q.Set("alpn", str("alpn"))
	q.Set("fp", str("fp"))
	q.Set("allowInsecure", str("allowInsecure"))
	q.Set("pbk", str("pbk"))
	q.Set("sid", str("sid"))
	hostHdr := str("host")
	if t := tlsOpts(q, str("tls"), host, hostHdr); t != nil {
		ob["tls"] = t
	}
	tr, err := transportOpts(str("net"), hostHdr, str("path"), str("path"), str("type"))
	if err != nil {
		return Server{}, err
	}
	if tr != nil {
		ob["transport"] = tr
	}
	return Server{Name: nameOr(str("ps"), host, port), Type: "vmess", Host: host, Port: port, Outbound: ob}, nil
}

func parseSS(raw string) (Server, error) {
	body := raw[strings.Index(raw, "://")+3:]
	name := ""
	if i := strings.Index(body, "#"); i >= 0 {
		name = unescape(body[i+1:])
		body = body[:i]
	}
	// Legacy form: ss://BASE64(method:pass@host:port)
	if !strings.Contains(body, "@") {
		main := body
		if i := strings.IndexAny(main, "?/"); i >= 0 {
			main = main[:i]
		}
		dec, err := b64(main)
		if err != nil {
			return Server{}, errors.New("bad ss link")
		}
		body = string(dec) + body[len(main):]
	}
	u, err := splitURI("ss://" + body)
	if err != nil {
		return Server{}, err
	}
	port, err := portOf(u.port)
	if err != nil {
		return Server{}, err
	}
	userinfo := u.user
	if dec, err := b64(unescape(userinfo)); err == nil && strings.Contains(string(dec), ":") {
		userinfo = string(dec)
	} else {
		userinfo = unescape(userinfo)
	}
	method, password, ok := strings.Cut(userinfo, ":")
	if !ok {
		return Server{}, errors.New("ss link missing method:password")
	}
	ob := map[string]any{
		"type":        "shadowsocks",
		"server":      u.host,
		"server_port": port,
		"method":      method,
		"password":    password,
	}
	if plugin := u.query.Get("plugin"); plugin != "" {
		p, opts, _ := strings.Cut(plugin, ";")
		if p == "simple-obfs" {
			p = "obfs-local"
		}
		ob["plugin"] = p
		if opts != "" {
			ob["plugin_opts"] = opts
		}
	}
	if name == "" {
		name = u.name
	}
	return Server{Name: nameOr(name, u.host, port), Type: "shadowsocks", Host: u.host, Port: port, Outbound: ob}, nil
}

func parseHysteria2(raw string) (Server, error) {
	u, err := splitURI(raw)
	if err != nil {
		return Server{}, err
	}
	q := u.query
	portSpec := u.port
	if portSpec == "" {
		portSpec = "443"
	}
	port, err := portOf(portSpec)
	if err != nil {
		return Server{}, err
	}
	ob := map[string]any{
		"type":        "hysteria2",
		"server":      u.host,
		"server_port": port,
		"password":    unescape(u.user),
	}
	// multi-port "443,20000-30000" or ?mport=20000-30000
	var ranges []string
	spec := portSpec
	if mp := q.Get("mport"); mp != "" {
		spec = mp
	}
	if strings.ContainsAny(spec, ",-") {
		for _, part := range strings.Split(spec, ",") {
			part = strings.TrimSpace(part)
			if a, b, ok := strings.Cut(part, "-"); ok {
				ranges = append(ranges, a+":"+b)
			} else if part != "" {
				ranges = append(ranges, part+":"+part)
			}
		}
		ob["server_ports"] = ranges
	}
	if obfs := q.Get("obfs"); obfs != "" && obfs != "none" {
		ob["obfs"] = map[string]any{"type": obfs, "password": q.Get("obfs-password")}
	}
	t := tlsOpts(q, "tls", u.host, "")
	if _, ok := t["alpn"]; !ok {
		t["alpn"] = []string{"h3"}
	}
	delete(t, "utls") // QUIC has no uTLS
	ob["tls"] = t
	return Server{Name: nameOr(u.name, u.host, port), Type: "hysteria2", Host: u.host, Port: port, Outbound: ob}, nil
}

func parseTUIC(raw string) (Server, error) {
	u, err := splitURI(raw)
	if err != nil {
		return Server{}, err
	}
	port, err := portOf(u.port)
	if err != nil {
		return Server{}, err
	}
	q := u.query
	id, pass, _ := strings.Cut(unescape(u.user), ":")
	ob := map[string]any{
		"type":        "tuic",
		"server":      u.host,
		"server_port": port,
		"uuid":        id,
		"password":    pass,
	}
	if cc := q.Get("congestion_control"); cc != "" {
		ob["congestion_control"] = cc
	}
	if m := q.Get("udp_relay_mode"); m != "" {
		ob["udp_relay_mode"] = m
	}
	t := tlsOpts(q, "tls", u.host, "")
	if truthy(q.Get("disable_sni")) {
		t["disable_sni"] = true
	}
	if _, ok := t["alpn"]; !ok {
		t["alpn"] = []string{"h3"}
	}
	delete(t, "utls")
	ob["tls"] = t
	return Server{Name: nameOr(u.name, u.host, port), Type: "tuic", Host: u.host, Port: port, Outbound: ob}, nil
}
