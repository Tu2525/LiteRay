package main

// Small animation helpers. Gio is immediate mode, so an animation is just a
// value computed from the frame time; while one is running we ask for another
// frame. Durations and easing follow M3 motion (short, decelerating).

import (
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/paint"
)

const (
	durFast   = 120 * time.Millisecond // hover / press
	durMedium = 220 * time.Millisecond // selection, switches, pages
	durDialog = 240 * time.Millisecond // dialog enter
	durExit   = 150 * time.Millisecond // dialog / menu exit
)

// easeOut is a cubic decelerate curve (M3 "emphasized decelerate"-ish).
func easeOut(t float32) float32 {
	t = clamp01(t)
	u := 1 - t
	return 1 - u*u*u
}

func clamp01(t float32) float32 {
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}

func lerp(a, b, t float32) float32 { return a + (b-a)*t }

// progress is how far (0..1, linear) an animation that began at t0 and lasts
// d has got. A zero t0 means "already finished". It keeps frames coming
// until the animation is done.
func progress(gtx C, t0 time.Time, d time.Duration) float32 {
	if t0.IsZero() {
		return 1
	}
	p := float32(gtx.Now.Sub(t0)) / float32(d)
	if p >= 1 {
		return 1
	}
	gtx.Execute(op.InvalidateCmd{})
	return clamp01(p)
}

// animKey identifies one animated value: the widget it belongs to plus a tag,
// so one widget can animate several things.
type animKey struct {
	p   any
	tag string
}

// tween animates towards whatever target it was last given, starting from
// wherever it currently is, so a change mid-way doesn't jump.
type tween struct {
	from, to [4]float32
	t0       time.Time
	d        time.Duration
}

func (t *tween) at(now time.Time) [4]float32 {
	p := easeOut(float32(now.Sub(t.t0)) / float32(t.d))
	var v [4]float32
	for i := range v {
		v[i] = lerp(t.from[i], t.to[i], p)
	}
	return v
}

func (m *M3) animV(gtx C, k animKey, target [4]float32, d time.Duration) [4]float32 {
	if m.anims == nil {
		m.anims = map[animKey]*tween{}
	}
	t := m.anims[k]
	if t == nil {
		t = &tween{from: target, to: target, d: d}
		m.anims[k] = t
		return target
	}
	if t.to != target {
		t.from, t.to, t.t0, t.d = t.at(gtx.Now), target, gtx.Now, d
	}
	if gtx.Now.Sub(t.t0) >= t.d {
		return t.to
	}
	gtx.Execute(op.InvalidateCmd{})
	return t.at(gtx.Now)
}

// animF animates a number.
func (m *M3) animF(gtx C, key any, tag string, target float32, d time.Duration) float32 {
	return m.animV(gtx, animKey{key, tag}, [4]float32{target}, d)[0]
}

// animC animates a color.
func (m *M3) animC(gtx C, key any, tag string, target color.NRGBA, d time.Duration) color.NRGBA {
	v := m.animV(gtx, animKey{key, tag}, [4]float32{float32(target.R), float32(target.G), float32(target.B), float32(target.A)}, d)
	b := func(f float32) uint8 { return uint8(min(255, max(0, f+0.5))) }
	return color.NRGBA{b(v[0]), b(v[1]), b(v[2]), b(v[3])}
}

// fadeIn returns the eased progress of an enter animation that began at t0.
func fadeIn(gtx C, t0 time.Time, d time.Duration) float32 { return easeOut(progress(gtx, t0, d)) }

// pushFade applies opacity a and a vertical offset of dy pixels. Pop both.
func pushFade(gtx C, a float32, dy int) (paint.OpacityStack, op.TransformStack) {
	o := paint.PushOpacity(gtx.Ops, a)
	t := op.Offset(image.Pt(0, dy)).Push(gtx.Ops)
	return o, t
}

// pushScale scales around center c.
func pushScale(gtx C, s float32, c image.Point) op.TransformStack {
	cf := f32.Pt(float32(c.X), float32(c.Y))
	return op.Affine(f32.Affine2D{}.Scale(cf, f32.Pt(s, s))).Push(gtx.Ops)
}
