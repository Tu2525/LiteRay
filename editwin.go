package main

// EditWin is a separate window for editing one server as a form (name,
// address, credentials, transport, TLS), like NekoRay's profile editor.
// The fields are turned back into a share link on save. Like the main
// window it is thrown away when closed.

import (
	"fmt"
	"strings"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"literay/internal/link"
)

// textBind ties an editor to a string field of link.Fields.
type textBind struct {
	ed  widget.Editor
	ptr *string
}

type EditWin struct {
	a    *App
	id   string
	w    *app.Window
	hwnd uintptr
	m    M3

	themeKey string
	fromSub  string // subscription name if the server came from one

	f       link.Fields
	decErr  error         // the link couldn't be split into fields
	rawEd   widget.Editor // fallback raw-link editor when decErr != nil
	binds   map[*string]*textBind
	dds     map[*string]*Dropdown
	checks  map[*bool]*widget.Clickable
	saveCl  widget.Clickable
	cancel  widget.Clickable
	copyCl  widget.Clickable
	colL    widget.List
	colR    widget.List
	saveErr string
	focused bool

	result    string // encoded link this frame
	resultErr error
	parsed    link.Server
}

// openEditor opens (or raises) the editor window for server id.
func (a *App) openEditor(id string) {
	cfg := a.st.Get()
	var name, raw, subID string
	found := false
	for _, e := range cfg.Servers {
		if e.ID == id {
			name, raw, subID, found = e.Name, e.Link, e.SubID, true
		}
	}
	if !found {
		return
	}
	a.uiMu.Lock()
	defer a.uiMu.Unlock()
	if ew := a.editors[id]; ew != nil {
		if ew.hwnd != 0 {
			restoreWindow(ew.hwnd)
		}
		return
	}
	ew := &EditWin{a: a, id: id, w: new(app.Window),
		binds: map[*string]*textBind{}, dds: map[*string]*Dropdown{}, checks: map[*bool]*widget.Clickable{}}
	ew.colL.Axis, ew.colR.Axis = layout.Vertical, layout.Vertical
	ew.f, ew.decErr = link.Decode(raw)
	ew.f.Name = name // the list name, not the link's #fragment
	if ew.f.Network == "tcp" && ew.f.HeaderType == "" {
		ew.f.HeaderType = "none"
	}
	ew.rawEd.SetText(raw)
	for _, s := range cfg.Subs {
		if s.ID == subID && subID != "" {
			ew.fromSub = s.Name
		}
	}
	if a.editors == nil {
		a.editors = map[string]*EditWin{}
	}
	a.editors[id] = ew
	go func() {
		ew.run(name)
		a.uiMu.Lock()
		if a.editors[id] == ew {
			delete(a.editors, id)
		}
		a.uiMu.Unlock()
	}()
}

func (ew *EditWin) run(name string) {
	ew.w.Option(app.Title("Edit server · "+name), app.Size(880, 620), app.MinSize(480, 420))
	sh := text.NewShaper(text.NoSystemFonts(), text.WithCollection(loadFonts()))
	th := material.NewTheme()
	th.Shaper = sh
	th.Face = uiFace
	ew.m = M3{s: ew.a.scheme(), sh: sh, th: th}
	var ops op.Ops
	for {
		switch e := ew.w.Event().(type) {
		case app.DestroyEvent:
			return
		case app.Win32ViewEvent:
			ew.hwnd = e.HWND
			ew.themeKey = ""
			if ew.hwnd != 0 {
				setWindowIcon(ew.hwnd)
			}
		case app.ConfigEvent:
			ew.m.s = ew.a.scheme()
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if k := fmt.Sprint(ew.m.s.Dark, ew.m.s.Surface); k != ew.themeKey && ew.hwnd != 0 {
				ew.themeKey = k
				styleTitleBar(ew.hwnd, ew.m.s.Dark, ew.m.s.SurfaceContainer, ew.m.s.OnSurface)
			}
			ew.frame(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (ew *EditWin) close() { ew.w.Perform(system.ActionClose) }

// encode turns the current fields into a link and checks it parses.
func (ew *EditWin) encode() {
	if ew.decErr != nil {
		ew.result = strings.TrimSpace(ew.rawEd.Text())
	} else {
		ew.result = ew.f.Encode()
	}
	ew.parsed, ew.resultErr = link.Parse(ew.result)
}

func (ew *EditWin) save() {
	if ew.resultErr != nil {
		return
	}
	if err := ew.a.editServer(ew.id, ew.f.Name, ew.result); err != nil {
		ew.saveErr = err.Error()
		return
	}
	ew.close()
}

// ---------- form pieces ----------

// field is a labelled text field bound to *p.
func (ew *EditWin) field(label string, p *string, hint string) layout.Widget {
	b := ew.binds[p]
	if b == nil {
		b = &textBind{ptr: p}
		b.ed.SingleLine = true
		b.ed.SetText(*p)
		ew.binds[p] = b
	}
	return ew.row(label, func(gtx C) D { return ew.m.formField(gtx, &b.ed, hint) })
}

// choice is a labelled dropdown bound to *p. A value not in opts (from an
// unusual link) is kept and listed.
func (ew *EditWin) choice(label string, p *string, opts ...string) layout.Widget {
	dd := ew.dds[p]
	if dd == nil {
		dd = new(Dropdown)
		ew.dds[p] = dd
	}
	has := false
	for _, o := range opts {
		has = has || o == *p
	}
	if !has {
		opts = append(opts, *p)
	}
	return ew.row(label, func(gtx C) D {
		d, v := ew.m.dropdown(gtx, dd, opts, *p)
		if v != *p {
			*p = v
			gtx.Execute(op.InvalidateCmd{})
		}
		return d
	})
}

// check is a checkbox bound to *p.
func (ew *EditWin) check(label string, p *bool) layout.Widget {
	cl := ew.checks[p]
	if cl == nil {
		cl = new(widget.Clickable)
		ew.checks[p] = cl
	}
	return ew.row("", func(gtx C) D {
		d, v := ew.m.checkRow(gtx, cl, label, *p)
		if v != *p {
			*p = v
			gtx.Execute(op.InvalidateCmd{})
		}
		return d
	})
}

// row lays out a label column and a control.
func (ew *EditWin) row(label string, w layout.Widget) layout.Widget {
	return func(gtx C) D {
		return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Dp(116)
					gtx.Constraints.Max.X = gtx.Constraints.Min.X
					return ew.m.body1(gtx, label, ew.m.s.OnSurfaceVariant)
				}),
				layout.Flexed(1, w),
			)
		})
	}
}

// section is a titled card of rows.
func (ew *EditWin) section(title string, rows ...layout.Widget) layout.Widget {
	m := &ew.m
	return func(gtx C) D {
		return layout.Inset{Bottom: 16}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Left: 4, Bottom: 6}.Layout(gtx, func(gtx C) D {
						return m.text(gtx, title, 13, font.SemiBold, m.s.Primary, 1)
					})
				}),
				layout.Rigid(func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return card(gtx, m.s.SurfaceContainerLow, 16, 12, func(gtx C) D {
						ch := make([]layout.FlexChild, len(rows))
						for i, r := range rows {
							ch[i] = layout.Rigid(r)
						}
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...)
					})
				}),
			)
		})
	}
}

var protoTitle = map[string]string{"vless": "VLESS", "vmess": "VMess", "trojan": "Trojan", "ss": "Shadowsocks", "hysteria2": "Hysteria2", "tuic": "TUIC"}

var ssMethods = []string{
	"aes-128-gcm", "aes-256-gcm", "chacha20-ietf-poly1305", "xchacha20-ietf-poly1305",
	"2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm", "2022-blake3-chacha20-poly1305", "none",
}

var fingerprints = []string{"", "chrome", "firefox", "safari", "edge", "ios", "android", "360", "qq", "random", "randomized"}

// leftSections: common info and the protocol's credentials.
func (ew *EditWin) leftSections() []layout.Widget {
	f := &ew.f
	common := ew.section("Common",
		ew.field("Name", &f.Name, "Server name"),
		ew.field("Address", &f.Address, "example.com"),
		ew.field("Port", &f.Port, "443"),
	)
	var rows []layout.Widget
	switch f.Scheme {
	case "vless":
		rows = append(rows, ew.field("UUID", &f.UUID, ""), ew.choice("Flow", &f.Flow, "", "xtls-rprx-vision"))
	case "vmess":
		rows = append(rows, ew.field("UUID", &f.UUID, ""), ew.field("Alter ID", &f.AlterID, "0"),
			ew.choice("Encryption", &f.VMessSec, "auto", "aes-128-gcm", "chacha20-poly1305", "none", "zero"))
	case "trojan":
		rows = append(rows, ew.field("Password", &f.Password, ""))
	case "ss":
		rows = append(rows, ew.choice("Method", &f.Method, ssMethods...), ew.field("Password", &f.Password, ""),
			ew.field("Plugin", &f.Plugin, "obfs-local;obfs=http;obfs-host=…"))
	case "hysteria2":
		rows = append(rows, ew.field("Password", &f.Password, ""), ew.choice("Obfuscation", &f.Obfs, "", "salamander"))
		if f.Obfs != "" {
			rows = append(rows, ew.field("Obfs password", &f.ObfsPassword, ""))
		}
		rows = append(rows, ew.field("Port hopping", &f.MPort, "20000-30000"))
	case "tuic":
		rows = append(rows, ew.field("UUID", &f.UUID, ""), ew.field("Password", &f.Password, ""),
			ew.choice("Congestion", &f.Congestion, "", "bbr", "cubic", "new_reno"),
			ew.choice("UDP relay", &f.UDPRelay, "", "native", "quic"))
	}
	return []layout.Widget{common, ew.section(protoTitle[f.Scheme], rows...)}
}

// rightSections: transport and TLS.
func (ew *EditWin) rightSections() []layout.Widget {
	f := &ew.f
	var out []layout.Widget
	quic := f.Scheme == "hysteria2" || f.Scheme == "tuic"
	if f.Scheme == "vless" || f.Scheme == "vmess" || f.Scheme == "trojan" {
		rows := []layout.Widget{ew.choice("Network", &f.Network, "tcp", "ws", "grpc", "http", "httpupgrade", "quic")}
		switch f.Network {
		case "tcp":
			rows = append(rows, ew.choice("Header", &f.HeaderType, "none", "http"))
			if f.HeaderType == "http" {
				rows = append(rows, ew.field("Host", &f.Host, ""), ew.field("Path", &f.Path, "/"))
			}
		case "ws":
			rows = append(rows, ew.field("Path", &f.Path, "/"), ew.field("Host", &f.Host, ""),
				ew.field("Early data", &f.EarlyData, "0 = off, e.g. 2048"))
		case "grpc":
			rows = append(rows, ew.field("Service name", &f.ServiceName, ""))
		case "http", "httpupgrade":
			rows = append(rows, ew.field("Path", &f.Path, "/"), ew.field("Host", &f.Host, ""))
		}
		out = append(out, ew.section("Transport", rows...))
	}
	var rows []layout.Widget
	if !quic {
		secs := []string{"none", "tls", "reality"}
		if f.Scheme != "vless" {
			secs = secs[:2]
		}
		rows = append(rows, ew.choice("Security", &f.Security, secs...))
	}
	if f.Security != "none" {
		rows = append(rows, ew.field("SNI", &f.SNI, "Server name; defaults to the address"),
			ew.field("ALPN", &f.ALPN, "h2,http/1.1"))
		if !quic {
			rows = append(rows, ew.choice("Fingerprint", &f.Fingerprint, fingerprints...))
		}
		if f.Security == "reality" {
			rows = append(rows, ew.field("Public key", &f.PublicKey, ""), ew.field("Short ID", &f.ShortID, ""))
		}
		rows = append(rows, ew.check("Allow insecure (skip certificate check)", &f.Insecure))
		if f.Scheme == "tuic" {
			rows = append(rows, ew.check("Disable SNI", &f.DisableSNI))
		}
	}
	return append(out, ew.section("TLS", rows...))
}

// ---------- frame ----------

func (ew *EditWin) frame(gtx C) {
	m := &ew.m
	s := m.s
	paint.Fill(gtx.Ops, s.SurfaceContainer)

	save := false
	for {
		e, ok := gtx.Event(key.Filter{Name: key.NameEscape}, key.Filter{Name: "S", Required: key.ModShortcut})
		if !ok {
			break
		}
		if ke, ok := e.(key.Event); ok && ke.State == key.Press {
			if ke.Name == key.NameEscape {
				ew.close()
				return
			}
			save = true
		}
	}
	if ew.cancel.Clicked(gtx) {
		ew.close()
		return
	}
	ew.sync()
	save = ew.saveCl.Clicked(gtx) || save
	if ew.copyCl.Clicked(gtx) && ew.resultErr == nil {
		setClipboardText(ew.result)
	}

	layout.Inset{Top: 16, Left: 20, Right: 20, Bottom: 16}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(ew.header),
			vgap(16),
			layout.Flexed(1, ew.body),
			vgap(12),
			layout.Rigid(ew.footer),
		)
	})
	// Save after layout: the editors have taken in this frame's typing by
	// now (Ctrl+S can arrive in the same frame as the last keystrokes).
	if save {
		ew.sync()
		ew.save()
	}
}

// sync copies editor text into the fields and rebuilds the link.
func (ew *EditWin) sync() {
	for _, b := range ew.binds {
		if t := b.ed.Text(); t != *b.ptr {
			*b.ptr = t
			ew.saveErr = ""
		}
	}
	ew.encode()
}

func (ew *EditWin) header(gtx C) D {
	m := &ew.m
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx C) D { return m.headline(gtx, "Edit server") }),
		hgap(12),
		layout.Rigid(func(gtx C) D {
			t := protoTitle[ew.f.Scheme]
			if t == "" {
				return D{}
			}
			return m.badge(gtx, t, m.s.SecondaryContainer, m.s.OnSecondaryContainer)
		}),
		layout.Flexed(1, func(gtx C) D {
			if ew.fromSub == "" {
				return D{}
			}
			return layout.E.Layout(gtx, func(gtx C) D {
				return m.text(gtx, "From \""+ew.fromSub+"\": updating it replaces edits", 12, font.Normal, m.s.Tertiary, 1)
			})
		}),
	)
}

func (ew *EditWin) body(gtx C) D {
	m := &ew.m
	gtx.Constraints.Min = gtx.Constraints.Max
	if ew.decErr != nil {
		// Couldn't split into fields: edit the link text instead.
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return m.body(gtx, "This link can't be shown as fields ("+ew.decErr.Error()+"). Edit it directly:", m.s.OnSurfaceVariant)
			}),
			vgap(10),
			layout.Rigid(func(gtx C) D {
				return m.formBox(gtx, gtx.Focused(&ew.rawEd), func(gtx C) D {
					return layout.Inset{Top: 8, Bottom: 8}.Layout(gtx, func(gtx C) D {
						e := material.Editor(m.th, &ew.rawEd, "vless://…")
						e.Font = font.Font{Typeface: "Consolas"}
						e.TextSize = 13
						e.Color = m.s.OnSurface
						return e.Layout(gtx)
					})
				})
			}),
		)
	}
	left, right := ew.leftSections(), ew.rightSections()
	col := func(l *widget.List, items []layout.Widget) layout.Widget {
		return func(gtx C) D {
			return m.list(gtx, l, len(items), func(gtx C, i int) D {
				return layout.Inset{Right: 8}.Layout(gtx, items[i])
			})
		}
	}
	if gtx.Constraints.Max.X < gtx.Dp(720) {
		return col(&ew.colL, append(left, right...))(gtx)
	}
	return layout.Flex{}.Layout(gtx,
		layout.Flexed(1, col(&ew.colL, left)),
		hgap(16),
		layout.Flexed(1, col(&ew.colR, right)),
	)
}

func (ew *EditWin) footer(gtx C) D {
	m := &ew.m
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx C) D {
			switch {
			case ew.saveErr != "":
				return m.body1(gtx, "Couldn't save: "+ew.saveErr, m.s.Error)
			case ew.resultErr != nil:
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D { return icon(gtx, icInfo, 18, m.s.Error) }),
					hgap(8),
					layout.Flexed(1, func(gtx C) D { return m.body1(gtx, ew.resultErr.Error(), m.s.Error) }),
				)
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return m.button(gtx, &ew.copyCl, btnText, icCopy, "Copy link") }),
			)
		}),
		layout.Rigid(func(gtx C) D { return m.button(gtx, &ew.cancel, btnText, nil, "Cancel") }),
		hgap(8),
		layout.Rigid(func(gtx C) D {
			if ew.resultErr != nil {
				return m.disabledButton(gtx, "Save")
			}
			return m.button(gtx, &ew.saveCl, btnFilled, icCheck, "Save")
		}),
	)
}
