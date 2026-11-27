package main

// A small Material 3 component kit on top of Gio. Metrics follow the M3
// spec (m3.material.io): 40dp buttons with full-pill corners, 12dp cards,
// 52x32 switches, 80dp navigation rail with 56x32 active indicator, 28dp
// dialogs, state layers at 8% (hover) and 10% (pressed).

import (
	"image"
	"image/color"
	"os"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

// ---------- fonts & icons ----------

const uiFace = "Segoe UI"

// loadFonts uses Windows' Segoe UI (Variable on Windows 11) for a native
// feel, falling back to Go fonts. Consolas is used for the log.
func loadFonts() []font.FontFace {
	var faces []font.FontFace
	add := func(file, typeface string, w font.Weight) {
		b, err := os.ReadFile(`C:\Windows\Fonts\` + file)
		if err != nil {
			return
		}
		f, err := opentype.Parse(b)
		if err != nil {
			return
		}
		faces = append(faces, font.FontFace{Font: font.Font{Typeface: font.Typeface(typeface), Weight: w}, Face: f})
	}
	add("segoeui.ttf", uiFace, font.Normal)
	add("seguisb.ttf", uiFace, font.SemiBold)
	add("segoeuib.ttf", uiFace, font.Bold)
	add("consola.ttf", "Consolas", font.Normal)
	return append(faces, gofont.Collection()...)
}

func mustIcon(data []byte) *widget.Icon {
	ic, err := widget.NewIcon(data)
	if err != nil {
		panic(err)
	}
	return ic
}

var (
	icPower    = mustIcon(icons.ActionPowerSettingsNew)
	icServers  = mustIcon(icons.ActionDNS)
	icApps     = mustIcon(icons.NavigationApps)
	icSites    = mustIcon(icons.ActionLanguage)
	icSettings = mustIcon(icons.ActionSettings)
	icLog      = mustIcon(icons.ActionSubject)
	icPaste    = mustIcon(icons.ContentContentPaste)
	icSpeed    = mustIcon(icons.ActionTimeline)
	icRSS      = mustIcon(icons.CommunicationRSSFeed)
	icCheck    = mustIcon(icons.NavigationCheck)
	icDelete   = mustIcon(icons.ActionDelete)
	icEdit     = mustIcon(icons.EditorModeEdit)
	icCopy     = mustIcon(icons.ContentContentCopy)
	icInfo     = mustIcon(icons.ActionInfo)
	icAdd      = mustIcon(icons.ContentAdd)
	icFolder   = mustIcon(icons.FileFolderOpen)
	icRefresh  = mustIcon(icons.NavigationRefresh)
	icUp       = mustIcon(icons.NavigationArrowUpward)
	icDown     = mustIcon(icons.NavigationArrowDownward)
	icSearch   = mustIcon(icons.ActionSearch)
	icAuto     = mustIcon(icons.ActionAutorenew)
	icLock     = mustIcon(icons.ActionLock)
	icTitle    = mustIcon(icons.EditorTitle)
	icDropDown = mustIcon(icons.NavigationArrowDropDown)
	icUsage    = mustIcon(icons.DeviceDataUsage)
)

// ---------- kit ----------

type M3 struct {
	s  *Scheme
	sh *text.Shaper
	th *material.Theme

	anims map[animKey]*tween // running/settled animations, see anim.go
}

func (m *M3) text(gtx C, s string, size unit.Sp, w font.Weight, c color.NRGBA, maxLines int) D {
	return m.textAlign(gtx, s, size, w, c, maxLines, text.Start)
}

func (m *M3) textAlign(gtx C, s string, size unit.Sp, w font.Weight, c color.NRGBA, maxLines int, al text.Alignment) D {
	mac := op.Record(gtx.Ops)
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	mat := mac.Stop()
	return widget.Label{MaxLines: maxLines, Alignment: al, Truncator: "…"}.
		Layout(gtx, m.sh, font.Font{Typeface: uiFace, Weight: w}, size, s, mat)
}

// Type scale (M3).
func (m *M3) headline(gtx C, s string) D {
	return m.text(gtx, s, 24, font.Normal, m.s.OnSurface, 1)
}
func (m *M3) titleLarge(gtx C, s string, c color.NRGBA) D { return m.text(gtx, s, 22, font.Normal, c, 1) }
func (m *M3) titleMedium(gtx C, s string, c color.NRGBA) D {
	return m.text(gtx, s, 16, font.SemiBold, c, 1)
}
func (m *M3) body(gtx C, s string, c color.NRGBA) D  { return m.text(gtx, s, 14, font.Normal, c, 0) }
func (m *M3) body1(gtx C, s string, c color.NRGBA) D { return m.text(gtx, s, 14, font.Normal, c, 1) }
func (m *M3) bodyLarge(gtx C, s string, c color.NRGBA) D {
	return m.text(gtx, s, 16, font.Normal, c, 1)
}
func (m *M3) label(gtx C, s string, c color.NRGBA) D { return m.text(gtx, s, 12, font.SemiBold, c, 1) }

func rrect(gtx C, sz image.Point, r int, c color.NRGBA) {
	rr := clip.UniformRRect(image.Rectangle{Max: sz}, r)
	paint.FillShape(gtx.Ops, c, rr.Op(gtx.Ops))
}

func rrectCorners(gtx C, sz image.Point, nw, ne, se, sw int, c color.NRGBA) {
	rr := clip.RRect{Rect: image.Rectangle{Max: sz}, NW: nw, NE: ne, SE: se, SW: sw}
	paint.FillShape(gtx.Ops, c, rr.Op(gtx.Ops))
}

// strokeRRect draws an outline that sits fully inside sz. Gio strokes are
// centered on the path, and clickables clip to their bounds, so a stroke on
// the edge itself loses its outer half; the path is pulled in by width/2.
func strokeRRect(gtx C, sz image.Point, nw, ne, se, sw int, width float32, c color.NRGBA) {
	if sz.X <= 0 || sz.Y <= 0 || float32(sz.X) <= width || float32(sz.Y) <= width {
		return
	}
	h := width / 2
	sx := (float32(sz.X) - width) / float32(sz.X)
	sy := (float32(sz.Y) - width) / float32(sz.Y)
	defer op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(sx, sy)).Offset(f32.Pt(h, h))).Push(gtx.Ops).Pop()
	rr := clip.RRect{Rect: image.Rectangle{Max: sz}, NW: nw, NE: ne, SE: se, SW: sw}
	// The transform also scales the stroke; compensate so it keeps its width.
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: rr.Path(gtx.Ops), Width: width * 2 / (sx + sy)}.Op())
}

// stateLayer paints the M3 hover/press overlay, fading it in and out.
func (m *M3) stateLayer(gtx C, cl *widget.Clickable, sz image.Point, r int, on color.NRGBA) {
	var target float32
	switch {
	case cl.Pressed():
		target = 0.10
	case cl.Hovered():
		target = 0.08
	}
	if a := m.animF(gtx, cl, "state", target, durFast); a > 0.002 {
		rrect(gtx, sz, r, withAlpha(on, a))
	}
}

func icon(gtx C, ic *widget.Icon, size unit.Dp, c color.NRGBA) D {
	s := gtx.Dp(size)
	gtx.Constraints = layout.Exact(image.Pt(s, s))
	return ic.Layout(gtx, c)
}

func hgap(dp unit.Dp) layout.FlexChild { return layout.Rigid(layout.Spacer{Width: dp}.Layout) }
func vgap(dp unit.Dp) layout.FlexChild { return layout.Rigid(layout.Spacer{Height: dp}.Layout) }

// ---------- buttons ----------

type btnKind int

const (
	btnFilled btnKind = iota
	btnTonal
	btnOutlined
	btnText
	btnError
)

func (m *M3) button(gtx C, cl *widget.Clickable, kind btnKind, ic *widget.Icon, label string) D {
	var bg, fg color.NRGBA
	switch kind {
	case btnFilled:
		bg, fg = m.s.Primary, m.s.OnPrimary
	case btnTonal:
		bg, fg = m.s.SecondaryContainer, m.s.OnSecondaryContainer
	case btnOutlined, btnText:
		fg = m.s.Primary
	case btnError:
		bg, fg = m.s.Error, m.s.Surface
	}
	return cl.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		return layout.Background{}.Layout(gtx, func(gtx C) D {
			sz := gtx.Constraints.Min
			r := sz.Y / 2
			if bg.A > 0 {
				rrect(gtx, sz, r, bg)
			}
			if kind == btnOutlined {
				strokeRRect(gtx, sz, r, r, r, r, float32(gtx.Dp(1)), m.s.Outline)
			}
			m.stateLayer(gtx, cl, sz, r, fg)
			return D{Size: sz}
		}, func(gtx C) D {
			gtx.Constraints.Min = image.Point{}
			left := unit.Dp(24)
			if ic != nil {
				left = 16
			}
			if kind == btnText {
				left = 12
			}
			right := unit.Dp(24)
			if kind == btnText {
				right = 12
			}
			return layout.Inset{Left: left, Right: right, Top: 10, Bottom: 10}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						if ic == nil {
							return D{}
						}
						return layout.Inset{Right: 8}.Layout(gtx, func(gtx C) D { return icon(gtx, ic, 18, fg) })
					}),
					layout.Rigid(func(gtx C) D { return m.text(gtx, label, 14, font.SemiBold, fg, 1) }),
				)
			})
		})
	})
}

// disabledButton is a filled button that can't be pressed (M3: on-surface at
// 12% for the container, 38% for the label).
func (m *M3) disabledButton(gtx C, label string) D {
	return layout.Background{}.Layout(gtx, func(gtx C) D {
		sz := gtx.Constraints.Min
		rrect(gtx, sz, sz.Y/2, withAlpha(m.s.OnSurface, 0.12))
		return D{Size: sz}
	}, func(gtx C) D {
		return layout.Inset{Left: 24, Right: 24, Top: 10, Bottom: 10}.Layout(gtx, func(gtx C) D {
			return m.text(gtx, label, 14, font.SemiBold, withAlpha(m.s.OnSurface, 0.38), 1)
		})
	})
}

// iconButton is a 40dp standard icon button.
func (m *M3) iconButton(gtx C, cl *widget.Clickable, ic *widget.Icon, c color.NRGBA) D {
	return cl.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		sz := image.Pt(gtx.Dp(40), gtx.Dp(40))
		m.stateLayer(gtx, cl, sz, sz.X/2, c)
		off := gtx.Dp(8)
		defer op.Offset(image.Pt(off, off)).Push(gtx.Ops).Pop()
		icon(gtx, ic, 24, c)
		return D{Size: sz}
	})
}

// fab is the 56dp floating action button used at the top of the rail.
func (m *M3) fab(gtx C, cl *widget.Clickable, ic *widget.Icon, bg, fg color.NRGBA) D {
	return cl.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		sz := image.Pt(gtx.Dp(56), gtx.Dp(56))
		bg, fg := m.animC(gtx, cl, "bg", bg, durMedium), m.animC(gtx, cl, "fg", fg, durMedium)
		rrect(gtx, sz, gtx.Dp(16), bg)
		m.stateLayer(gtx, cl, sz, gtx.Dp(16), fg)
		off := gtx.Dp(16)
		st := op.Offset(image.Pt(off, off)).Push(gtx.Ops)
		icon(gtx, ic, 24, fg)
		st.Pop()
		return D{Size: sz}
	})
}

// ---------- containers ----------

// card draws an M3 filled card (12dp corners) behind w.
func card(gtx C, bg color.NRGBA, radius unit.Dp, pad unit.Dp, w layout.Widget) D {
	return layout.Background{}.Layout(gtx, func(gtx C) D {
		rrect(gtx, gtx.Constraints.Min, gtx.Dp(radius), bg)
		return D{Size: gtx.Constraints.Min}
	}, func(gtx C) D {
		return layout.UniformInset(pad).Layout(gtx, w)
	})
}

// ---------- selection controls ----------

// switchCtl is the M3 switch (52x32). Returns true if toggled this frame.
func (m *M3) switchCtl(gtx C, cl *widget.Clickable, on bool) (D, bool) {
	toggled := cl.Clicked(gtx)
	if toggled {
		on = !on
	}
	d := cl.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		w, h := gtx.Dp(52), gtx.Dp(32)
		sz := image.Pt(w, h)
		var target float32
		if on {
			target = 1
		}
		t := m.animF(gtx, cl, "switch", target, durMedium) // 0 = off, 1 = on
		// Track: off-track with outline cross-fades into the primary track.
		rrect(gtx, sz, h/2, m.s.SurfaceContainerHighest)
		if t < 1 {
			strokeRRect(gtx, sz, h/2, h/2, h/2, h/2, float32(gtx.Dp(2)), withAlpha(m.s.Outline, 1-t))
		}
		if t > 0 {
			rrect(gtx, sz, h/2, withAlpha(m.s.Primary, t))
		}
		// Thumb slides and grows; its hover halo follows it.
		d := int(lerp(float32(gtx.Dp(16)), float32(gtx.Dp(24)), t))
		if cl.Pressed() {
			d = gtx.Dp(28)
		}
		cx := int(lerp(float32(h/2), float32(w-h/2), t))
		col := mix(m.s.Outline, m.s.OnPrimary, t)
		if a := m.animF(gtx, cl, "halo", boolF(cl.Hovered() || cl.Pressed()), durFast); a > 0.01 {
			hd := gtx.Dp(40)
			st := op.Offset(image.Pt(cx-hd/2, h/2-hd/2)).Push(gtx.Ops)
			rrect(gtx, image.Pt(hd, hd), hd/2, withAlpha(m.s.OnSurface, 0.08*a))
			st.Pop()
		}
		st := op.Offset(image.Pt(cx-d/2, h/2-d/2)).Push(gtx.Ops)
		rrect(gtx, image.Pt(d, d), d/2, col)
		st.Pop()
		if t > 0.5 {
			st := op.Offset(image.Pt(cx-gtx.Dp(8), h/2-gtx.Dp(8))).Push(gtx.Ops)
			icon(gtx, icCheck, 16, withAlpha(m.s.Primary, (t-0.5)*2))
			st.Pop()
		}
		return D{Size: sz}
	})
	return d, toggled
}

func (m *M3) checkbox(gtx C, checked bool) D {
	s := gtx.Dp(18)
	sz := image.Pt(s, s)
	if checked {
		rrect(gtx, sz, gtx.Dp(2), m.s.Primary)
		icon(gtx, icCheck, 18, m.s.OnPrimary)
	} else {
		strokeRRect(gtx, sz, gtx.Dp(2), gtx.Dp(2), gtx.Dp(2), gtx.Dp(2), float32(gtx.Dp(2)), m.s.OnSurfaceVariant)
	}
	return D{Size: sz}
}

// segmented draws an M3 segmented button; returns the clicked index or -1.
func (m *M3) segmented(gtx C, cls []widget.Clickable, labels []string, sel int) (D, int) {
	clicked := -1
	for i := range cls {
		if cls[i].Clicked(gtx) {
			clicked = i
		}
	}
	if clicked >= 0 {
		sel = clicked
	}
	// Segments paint only their fills; the outline and dividers are drawn once
	// on top of the whole group, so shared edges aren't doubled or clipped.
	widths := make([]int, len(labels))
	children := make([]layout.FlexChild, len(labels))
	for i := range labels {
		i := i
		children[i] = layout.Rigid(func(gtx C) D {
			d := cls[i].Layout(gtx, func(gtx C) D {
				pointer.CursorPointer.Add(gtx.Ops)
				return layout.Background{}.Layout(gtx, func(gtx C) D {
					sz := gtx.Constraints.Min
					r := sz.Y / 2
					nw, sw, ne, se := 0, 0, 0, 0
					if i == 0 {
						nw, sw = r, r
					}
					if i == len(labels)-1 {
						ne, se = r, r
					}
					if a := m.animF(gtx, &cls[i], "sel", boolF(i == sel), durMedium); a > 0.01 {
						rrectCorners(gtx, sz, nw, ne, se, sw, withAlpha(m.s.SecondaryContainer, a))
					}
					if a := m.animF(gtx, &cls[i], "hover", boolF(cls[i].Hovered()), durFast); a > 0.01 {
						rrectCorners(gtx, sz, nw, ne, se, sw, withAlpha(m.s.OnSurface, 0.08*a))
					}
					return D{Size: sz}
				}, func(gtx C) D {
					fg := m.s.OnSurface
					if i == sel {
						fg = m.s.OnSecondaryContainer
					}
					return layout.Inset{Left: 16, Right: 16, Top: 10, Bottom: 10}.Layout(gtx, func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								if i != sel {
									return D{}
								}
								return layout.Inset{Right: 8}.Layout(gtx, func(gtx C) D { return icon(gtx, icCheck, 18, fg) })
							}),
							layout.Rigid(func(gtx C) D { return m.text(gtx, labels[i], 14, font.SemiBold, fg, 1) }),
						)
					})
				})
			})
			widths[i] = d.Size.X
			return d
		})
	}
	d := layout.Stack{}.Layout(gtx,
		layout.Stacked(func(gtx C) D { return layout.Flex{}.Layout(gtx, children...) }),
		layout.Expanded(func(gtx C) D {
			sz := gtx.Constraints.Min
			r := sz.Y / 2
			lw := gtx.Dp(1)
			strokeRRect(gtx, sz, r, r, r, r, float32(lw), m.s.Outline)
			x := 0
			for _, w := range widths[:len(widths)-1] {
				x += w
				paint.FillShape(gtx.Ops, m.s.Outline, clip.Rect{Min: image.Pt(x-lw/2, 0), Max: image.Pt(x-lw/2+lw, sz.Y)}.Op())
			}
			return D{Size: sz}
		}),
	)
	return d, clicked
}

// tooltip lays out w inside cl and, while it is hovered, floats tip in a
// small card to the left of it (drawn deferred, so it sits above siblings
// and isn't clipped by lists).
func (m *M3) tooltip(gtx C, cl *widget.Clickable, tip string, w layout.Widget) D {
	d := cl.Layout(gtx, w)
	a := m.animF(gtx, cl, "tip", boolF(cl.Hovered()), durMedium)
	if a < 0.01 {
		return d
	}
	mac := op.Record(gtx.Ops)
	fade := paint.PushOpacity(gtx.Ops, a)
	tg := gtx
	tg.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(320), gtx.Dp(400))}
	td := card(tg, m.s.InverseSurface, 8, 12, func(gtx C) D {
		return m.text(gtx, tip, 13, font.Normal, m.s.InverseOnSurface, 0)
	})
	fade.Pop()
	call := mac.Stop()
	// Slides in a few dp from the right as it fades in.
	pos := image.Pt(-td.Size.X-gtx.Dp(8)+int((1-a)*float32(gtx.Dp(6))), (d.Size.Y-td.Size.Y)/2)
	st := op.Offset(pos).Push(gtx.Ops)
	op.Defer(gtx.Ops, call)
	st.Pop()
	return d
}

// chip is an M3 assist chip (32dp, 8dp corners).
func (m *M3) chip(gtx C, cl *widget.Clickable, ic *widget.Icon, label string) D {
	return cl.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		return layout.Background{}.Layout(gtx, func(gtx C) D {
			sz := gtx.Constraints.Min
			r := gtx.Dp(8)
			strokeRRect(gtx, sz, r, r, r, r, float32(gtx.Dp(1)), m.s.OutlineVariant)
			m.stateLayer(gtx, cl, sz, r, m.s.OnSurface)
			return D{Size: sz}
		}, func(gtx C) D {
			return layout.Inset{Left: 8, Right: 12, Top: 6, Bottom: 6}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D { return icon(gtx, ic, 18, m.s.Primary) }),
					hgap(8),
					layout.Rigid(func(gtx C) D { return m.text(gtx, label, 14, font.SemiBold, m.s.OnSurface, 1) }),
				)
			})
		})
	})
}

// badge is a small tonal label (e.g. latency, protocol).
func (m *M3) badge(gtx C, label string, bg, fg color.NRGBA) D {
	return layout.Background{}.Layout(gtx, func(gtx C) D {
		rrect(gtx, gtx.Constraints.Min, gtx.Dp(8), bg)
		return D{Size: gtx.Constraints.Min}
	}, func(gtx C) D {
		return layout.Inset{Left: 8, Right: 8, Top: 3, Bottom: 3}.Layout(gtx, func(gtx C) D {
			return m.text(gtx, label, 12, font.SemiBold, fg, 1)
		})
	})
}

// ---------- text field ----------

// textField is an M3 outlined text field with its label above.
func (m *M3) textField(gtx C, ed *widget.Editor, label, hint string) D {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			if label == "" {
				return D{}
			}
			return layout.Inset{Bottom: 6, Left: 4}.Layout(gtx, func(gtx C) D { return m.label(gtx, label, m.s.OnSurfaceVariant) })
		}),
		layout.Rigid(func(gtx C) D {
			focused := gtx.Focused(ed)
			return layout.Background{}.Layout(gtx, func(gtx C) D {
				sz := gtx.Constraints.Min
				r := gtx.Dp(8)
				if focused {
					strokeRRect(gtx, sz, r, r, r, r, float32(gtx.Dp(2)), m.s.Primary)
				} else {
					strokeRRect(gtx, sz, r, r, r, r, float32(gtx.Dp(1)), m.s.Outline)
				}
				return D{Size: sz}
			}, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Inset{Left: 16, Right: 16, Top: 13, Bottom: 13}.Layout(gtx, func(gtx C) D {
					e := material.Editor(m.th, ed, hint)
					e.Font = font.Font{Typeface: uiFace}
					e.TextSize = 15
					e.Color = m.s.OnSurface
					e.HintColor = m.s.OnSurfaceVariant
					e.SelectionColor = withAlpha(m.s.Primary, 0.35)
					return e.Layout(gtx)
				})
			})
		}),
	)
}

// ---------- compact form controls (editor window) ----------

const formH = 36 // dp, height of form fields and dropdowns

// formBox draws the outlined 36dp box shared by form fields and dropdowns.
func (m *M3) formBox(gtx C, active bool, w layout.Widget) D {
	return layout.Background{}.Layout(gtx, func(gtx C) D {
		sz := gtx.Constraints.Min
		r := gtx.Dp(8)
		rrect(gtx, sz, r, m.s.SurfaceContainerLowest)
		if active {
			strokeRRect(gtx, sz, r, r, r, r, float32(gtx.Dp(2)), m.s.Primary)
		} else {
			strokeRRect(gtx, sz, r, r, r, r, float32(gtx.Dp(1)), m.s.OutlineVariant)
		}
		return D{Size: sz}
	}, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		gtx.Constraints.Min.Y = gtx.Dp(formH)
		return layout.W.Layout(gtx, func(gtx C) D {
			// W keeps Min.Y, which would stretch w and pin it to the top.
			gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
			return layout.Inset{Left: 12, Right: 12}.Layout(gtx, w)
		})
	})
}

// formField is a compact single-line text field.
func (m *M3) formField(gtx C, ed *widget.Editor, hint string) D {
	return m.formBox(gtx, gtx.Focused(ed), func(gtx C) D {
		e := material.Editor(m.th, ed, hint)
		e.Font = font.Font{Typeface: uiFace}
		e.TextSize = 14
		e.Color = m.s.OnSurface
		e.HintColor = withAlpha(m.s.OnSurfaceVariant, 0.6)
		e.SelectionColor = withAlpha(m.s.Primary, 0.35)
		return e.Layout(gtx)
	})
}

// Dropdown is the state of one dropdown menu.
type Dropdown struct {
	cl, away widget.Clickable
	items    []widget.Clickable
	list     widget.List
	open     bool
	openT    time.Time // when the menu opened, for its enter animation
}

// optLabel shows "" as "None".
func optLabel(s string) string {
	if s == "" {
		return "None"
	}
	return s
}

// dropdown shows value in a box; clicking opens a menu of opts. It returns
// the new value (unchanged if nothing was picked).
func (m *M3) dropdown(gtx C, dd *Dropdown, opts []string, value string) (D, string) {
	if dd.cl.Clicked(gtx) {
		dd.open = !dd.open
		dd.openT = gtx.Now
	}
	if dd.away.Clicked(gtx) {
		dd.open = false
	}
	if len(dd.items) < len(opts) {
		dd.items = make([]widget.Clickable, len(opts))
	}
	for i := range opts {
		if dd.items[i].Clicked(gtx) {
			value, dd.open = opts[i], false
		}
	}
	d := dd.cl.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		return m.formBox(gtx, dd.open, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx C) D { return m.text(gtx, optLabel(value), 14, font.Normal, m.s.OnSurface, 1) }),
				layout.Rigid(func(gtx C) D { return icon(gtx, icDropDown, 20, m.s.OnSurfaceVariant) }),
			)
		})
	})
	if !dd.open {
		return d, value
	}
	// The menu and a full-window click-catcher are drawn deferred, on top
	// of everything and outside any list clipping.
	mac := op.Record(gtx.Ops)
	st := op.Offset(image.Pt(-5000, -5000)).Push(gtx.Ops)
	cg := gtx
	cg.Constraints = layout.Exact(image.Pt(10000+d.Size.X, 10000+d.Size.Y))
	dd.away.Layout(cg, func(gtx C) D { return D{Size: gtx.Constraints.Min} })
	st.Pop()
	// Menu fades in and drops down a few dp.
	p := fadeIn(gtx, dd.openT, durMedium)
	fade := paint.PushOpacity(gtx.Ops, p)
	st = op.Offset(image.Pt(0, d.Size.Y+gtx.Dp(4)-int((1-p)*float32(gtx.Dp(8))))).Push(gtx.Ops)
	mg := gtx
	mg.Constraints = layout.Constraints{Min: image.Pt(d.Size.X, 0), Max: image.Pt(d.Size.X, gtx.Dp(280))}
	dd.list.Axis = layout.Vertical
	layout.Background{}.Layout(mg, func(gtx C) D {
		rrect(gtx, gtx.Constraints.Min, gtx.Dp(8), m.s.SurfaceContainerHighest)
		strokeRRect(gtx, gtx.Constraints.Min, gtx.Dp(8), gtx.Dp(8), gtx.Dp(8), gtx.Dp(8), float32(gtx.Dp(1)), m.s.OutlineVariant)
		return D{Size: gtx.Constraints.Min}
	}, func(gtx C) D {
		return layout.UniformInset(4).Layout(gtx, func(gtx C) D {
			return m.list(gtx, &dd.list, len(opts), func(gtx C, i int) D {
				return dd.items[i].Layout(gtx, func(gtx C) D {
					pointer.CursorPointer.Add(gtx.Ops)
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Background{}.Layout(gtx, func(gtx C) D {
						sz := gtx.Constraints.Min
						if opts[i] == value {
							rrect(gtx, sz, gtx.Dp(6), m.s.SecondaryContainer)
						}
						m.stateLayer(gtx, &dd.items[i], sz, gtx.Dp(6), m.s.OnSurface)
						return D{Size: sz}
					}, func(gtx C) D {
						return layout.Inset{Left: 10, Right: 10, Top: 8, Bottom: 8}.Layout(gtx, func(gtx C) D {
							return m.text(gtx, optLabel(opts[i]), 14, font.Normal, m.s.OnSurface, 1)
						})
					})
				})
			})
		})
	})
	st.Pop()
	fade.Pop()
	op.Defer(gtx.Ops, mac.Stop())
	return d, value
}

// checkRow is a checkbox with a label; returns the new state.
func (m *M3) checkRow(gtx C, cl *widget.Clickable, label string, on bool) (D, bool) {
	if cl.Clicked(gtx) {
		on = !on
	}
	d := cl.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		gtx.Constraints.Min.Y = gtx.Dp(formH)
		return layout.W.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.Y = 0
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return m.checkbox(gtx, on) }),
				hgap(10),
				layout.Rigid(func(gtx C) D { return m.body1(gtx, label, m.s.OnSurface) }),
			)
		})
	})
	return d, on
}

// ---------- navigation rail ----------

func (m *M3) railItem(gtx C, cl *widget.Clickable, ic *widget.Icon, label string, sel bool) D {
	return cl.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		w := gtx.Dp(80)
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				iw, ih := gtx.Dp(56), gtx.Dp(32)
				st := op.Offset(image.Pt((w-iw)/2, 0)).Push(gtx.Ops)
				// Active indicator grows out from the center (M3 rail).
				if t := m.animF(gtx, cl, "rail", boolF(sel), durMedium+80*time.Millisecond); t > 0.01 {
					pw := int(float32(iw) * t)
					st := op.Offset(image.Pt((iw-pw)/2, 0)).Push(gtx.Ops)
					rrect(gtx, image.Pt(pw, ih), min(ih/2, pw/2), withAlpha(m.s.SecondaryContainer, min(1, t*1.5)))
					st.Pop()
				}
				m.stateLayer(gtx, cl, image.Pt(iw, ih), ih/2, m.s.OnSurface)
				c := m.s.OnSurfaceVariant
				if sel {
					c = m.s.OnSecondaryContainer
				}
				c = m.animC(gtx, cl, "railfg", c, durMedium)
				st2 := op.Offset(image.Pt((iw-gtx.Dp(24))/2, (ih-gtx.Dp(24))/2)).Push(gtx.Ops)
				icon(gtx, ic, 24, c)
				st2.Pop()
				st.Pop()
				return D{Size: image.Pt(w, ih)}
			}),
			vgap(4),
			layout.Rigid(func(gtx C) D {
				gtx.Constraints = layout.Exact(image.Pt(w, gtx.Dp(16)))
				c, wt := m.s.OnSurfaceVariant, font.Normal
				if sel {
					c, wt = m.s.OnSurface, font.SemiBold
				}
				return m.textAlign(gtx, label, 12, wt, c, 1, text.Middle)
			}),
		)
	})
}

// ---------- overlays ----------

// scrim dims the window behind dialogs (a = 0..1 for fading) and, while
// interactive, swallows clicks.
func scrim(gtx C, cl *widget.Clickable, s *Scheme, a float32, interactive bool) {
	fill := func(gtx C) D {
		paint.FillShape(gtx.Ops, withAlpha(s.Scrim, 0.32*a), clip.Rect{Max: gtx.Constraints.Max}.Op())
		return D{Size: gtx.Constraints.Max}
	}
	if !interactive {
		fill(gtx)
		return
	}
	cl.Layout(gtx, fill)
}

// dialog draws a centered M3 dialog (28dp corners) with title, body and
// right-aligned actions.
func (m *M3) dialog(gtx C, title string, tall bool, body layout.Widget, actions ...layout.FlexChild) D {
	maxW := gtx.Dp(560)
	if mw := gtx.Constraints.Max.X - gtx.Dp(48); mw < maxW {
		maxW = mw
	}
	return layout.Center.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Max.X = maxW
		gtx.Constraints.Min.X = min(maxW, gtx.Dp(320))
		gtx.Constraints.Max.Y = min(gtx.Constraints.Max.Y-gtx.Dp(48), gtx.Dp(600))
		bodyChild := layout.Rigid(body)
		if tall {
			bodyChild = layout.Flexed(1, body)
		}
		return card(gtx, m.s.SurfaceContainerHigh, 28, 24, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return m.headline(gtx, title) }),
				vgap(16),
				bodyChild,
				vgap(24),
				layout.Rigid(func(gtx C) D {
					return layout.Flex{}.Layout(gtx, append([]layout.FlexChild{layout.Flexed(1, layout.Spacer{}.Layout)}, actions...)...)
				}),
			)
		})
	})
}

// snackbar shows a transient message at the bottom.
func (m *M3) snackbar(gtx C, msg string) D {
	return layout.S.Layout(gtx, func(gtx C) D {
		return layout.Inset{Bottom: 16}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(600))
			return card(gtx, m.s.InverseSurface, 8, 14, func(gtx C) D {
				return layout.Inset{Left: 2, Right: 2}.Layout(gtx, func(gtx C) D {
					return m.text(gtx, msg, 14, font.Normal, m.s.InverseOnSurface, 3)
				})
			})
		})
	})
}

// list wraps a vertical widget.List with an M3-colored scrollbar.
func (m *M3) list(gtx C, l *widget.List, n int, item layout.ListElement) D {
	ls := material.List(m.th, l)
	ls.Indicator.Color = withAlpha(m.s.OnSurfaceVariant, 0.5)
	ls.Indicator.HoverColor = withAlpha(m.s.OnSurfaceVariant, 0.8)
	ls.Track.Color = color.NRGBA{}
	return ls.Layout(gtx, n, item)
}

// img draws an image scaled to size dp.
func img(gtx C, op paint.ImageOp, size unit.Dp) D {
	s := gtx.Dp(size)
	gtx.Constraints = layout.Exact(image.Pt(s, s))
	return widget.Image{Src: op, Fit: widget.Contain, Scale: 1}.Layout(gtx)
}

// wrap lays widgets left to right, starting a new row when one won't fit.
func wrap(gtx C, hgapDp, vgapDp unit.Dp, ws ...layout.Widget) D {
	maxW := gtx.Constraints.Max.X
	hg, vg := gtx.Dp(hgapDp), gtx.Dp(vgapDp)
	cgtx := gtx
	cgtx.Constraints.Min = image.Point{}
	x, y, rowH, w := 0, 0, 0, 0
	for _, wd := range ws {
		mac := op.Record(gtx.Ops)
		d := wd(cgtx)
		call := mac.Stop()
		if x > 0 && x+d.Size.X > maxW {
			x, y, rowH = 0, y+rowH+vg, 0
		}
		st := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		st.Pop()
		x += d.Size.X
		w = max(w, x)
		x += hg
		rowH = max(rowH, d.Size.Y)
	}
	return D{Size: image.Pt(w, y+rowH)}
}
