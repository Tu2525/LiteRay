package main

// Material You color: build tonal palettes from one seed color and map them
// to Material 3 color roles. Tones are CIE L* (as in HCT); hue and chroma
// come from CIE LCh, which is close to HCT for UI purposes.

import (
	"image/color"
	"math"
)

type Scheme struct {
	Dark bool

	Primary, OnPrimary, PrimaryContainer, OnPrimaryContainer       color.NRGBA
	Secondary, SecondaryContainer, OnSecondaryContainer            color.NRGBA
	Tertiary, TertiaryContainer, OnTertiaryContainer               color.NRGBA
	Error, ErrorContainer, OnErrorContainer                        color.NRGBA
	Surface, OnSurface, OnSurfaceVariant                           color.NRGBA
	SurfaceContainerLowest, SurfaceContainerLow, SurfaceContainer  color.NRGBA
	SurfaceContainerHigh, SurfaceContainerHighest                  color.NRGBA
	Outline, OutlineVariant, InverseSurface, InverseOnSurface, Scrim color.NRGBA
	Good                                                           color.NRGBA // latency "fast"
}

type palette struct{ hue, chroma float64 }

func (p palette) tone(t float64) color.NRGBA { return lchToRGB(t, p.chroma, p.hue) }

// NewScheme builds a Material 3 "tonal spot" scheme from a seed color.
func NewScheme(seed color.NRGBA, dark bool) *Scheme {
	_, c, h := rgbToLCh(seed)
	// Fixed chroma levels of M3's "tonal spot" scheme (the Android default):
	// the seed only picks the hue, so any accent gives a calm palette.
	pc := 36.0
	if c < 8 { // gray seed: keep it mostly neutral
		pc = 10
	}
	P := palette{h, pc}
	S := palette{h, 16}
	T := palette{math.Mod(h+60, 360), 24}
	N := palette{h, 6}
	NV := palette{h, 8}
	E := palette{25, 70}
	G := palette{145, 45}
	s := &Scheme{Dark: dark, Scrim: color.NRGBA{A: 255}}
	if dark {
		s.Primary, s.OnPrimary, s.PrimaryContainer, s.OnPrimaryContainer = P.tone(80), P.tone(20), P.tone(30), P.tone(90)
		s.Secondary, s.SecondaryContainer, s.OnSecondaryContainer = S.tone(80), S.tone(30), S.tone(90)
		s.Tertiary, s.TertiaryContainer, s.OnTertiaryContainer = T.tone(80), T.tone(30), T.tone(90)
		s.Error, s.ErrorContainer, s.OnErrorContainer = E.tone(80), E.tone(30), E.tone(90)
		s.Surface, s.OnSurface, s.OnSurfaceVariant = N.tone(6), N.tone(90), NV.tone(80)
		s.SurfaceContainerLowest, s.SurfaceContainerLow, s.SurfaceContainer = N.tone(4), N.tone(10), N.tone(12)
		s.SurfaceContainerHigh, s.SurfaceContainerHighest = N.tone(17), N.tone(22)
		s.Outline, s.OutlineVariant, s.InverseSurface, s.InverseOnSurface = NV.tone(60), NV.tone(30), N.tone(90), N.tone(20)
		s.Good = G.tone(80)
	} else {
		s.Primary, s.OnPrimary, s.PrimaryContainer, s.OnPrimaryContainer = P.tone(40), P.tone(100), P.tone(90), P.tone(10)
		s.Secondary, s.SecondaryContainer, s.OnSecondaryContainer = S.tone(40), S.tone(90), S.tone(10)
		s.Tertiary, s.TertiaryContainer, s.OnTertiaryContainer = T.tone(40), T.tone(90), T.tone(10)
		s.Error, s.ErrorContainer, s.OnErrorContainer = E.tone(40), E.tone(90), E.tone(10)
		s.Surface, s.OnSurface, s.OnSurfaceVariant = N.tone(98), N.tone(10), NV.tone(30)
		s.SurfaceContainerLowest, s.SurfaceContainerLow, s.SurfaceContainer = N.tone(100), N.tone(96), N.tone(94)
		s.SurfaceContainerHigh, s.SurfaceContainerHighest = N.tone(92), N.tone(90)
		s.Outline, s.OutlineVariant, s.InverseSurface, s.InverseOnSurface = NV.tone(50), NV.tone(80), N.tone(20), N.tone(95)
		s.Good = G.tone(35)
	}
	return s
}

// ---- color math (sRGB <-> CIE Lab/LCh, D65) ----

func lin(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func delin(c float64) float64 {
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1/2.4) - 0.055
}

const xn, yn, zn = 0.95047, 1.0, 1.08883

func fLab(t float64) float64 {
	if t > 216.0/24389 {
		return math.Cbrt(t)
	}
	return (24389.0/27*t + 16) / 116
}

func fInv(t float64) float64 {
	if t3 := t * t * t; t3 > 216.0/24389 {
		return t3
	}
	return (116*t - 16) / (24389.0 / 27)
}

func rgbToLCh(c color.NRGBA) (l, ch, h float64) {
	r, g, b := lin(float64(c.R)/255), lin(float64(c.G)/255), lin(float64(c.B)/255)
	x := 0.4124*r + 0.3576*g + 0.1805*b
	y := 0.2126*r + 0.7152*g + 0.0722*b
	z := 0.0193*r + 0.1192*g + 0.9505*b
	fx, fy, fz := fLab(x/xn), fLab(y/yn), fLab(z/zn)
	l = 116*fy - 16
	A, B := 500*(fx-fy), 200*(fy-fz)
	ch = math.Hypot(A, B)
	h = math.Mod(math.Atan2(B, A)*180/math.Pi+360, 360)
	return
}

func labToRGB(l, a, b float64) (r, g, bl float64) {
	fy := (l + 16) / 116
	x, y, z := xn*fInv(fy+a/500), yn*fInv(fy), zn*fInv(fy-b/200)
	r = 3.2406*x - 1.5372*y - 0.4986*z
	g = -0.9689*x + 1.8758*y + 0.0415*z
	bl = 0.0557*x - 0.2040*y + 1.0570*z
	return
}

// lchToRGB finds the most chromatic in-gamut color at tone l and hue h,
// up to chroma c.
func lchToRGB(l, c, h float64) color.NRGBA {
	rad := h * math.Pi / 180
	in := func(c float64) (float64, float64, float64, bool) {
		r, g, b := labToRGB(l, c*math.Cos(rad), c*math.Sin(rad))
		ok := r >= -1e-4 && r <= 1.0001 && g >= -1e-4 && g <= 1.0001 && b >= -1e-4 && b <= 1.0001
		return r, g, b, ok
	}
	lo, hi := 0.0, c
	if _, _, _, ok := in(hi); ok {
		lo = hi
	} else {
		for i := 0; i < 24; i++ {
			mid := (lo + hi) / 2
			if _, _, _, ok := in(mid); ok {
				lo = mid
			} else {
				hi = mid
			}
		}
	}
	r, g, b, _ := in(lo)
	to := func(v float64) uint8 { return uint8(math.Round(math.Max(0, math.Min(1, delin(v))) * 255)) }
	return color.NRGBA{R: to(r), G: to(g), B: to(b), A: 255}
}

// withAlpha returns c with alpha a (0..1), for state layers and scrims.
func withAlpha(c color.NRGBA, a float32) color.NRGBA {
	c.A = uint8(math.Round(float64(clamp01(a)) * 255))
	return c
}

// mix blends a into b by t (0..1).
func mix(a, b color.NRGBA, t float32) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(lerp(float32(x), float32(y), clamp01(t)) + 0.5) }
	return color.NRGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), l(a.A, b.A)}
}

func boolF(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// Preset seed colors offered in Settings (Windows accent is the default).
var seedPresets = []color.NRGBA{
	{0x67, 0x50, 0xa4, 255}, // M3 baseline purple
	{0x00, 0x63, 0x9b, 255}, // blue
	{0x00, 0x6a, 0x6a, 255}, // teal
	{0x1f, 0xb3, 0x6b, 255}, // LiteRay green
	{0x8b, 0x50, 0x00, 255}, // amber
	{0xb3, 0x26, 0x1e, 255}, // red
	{0x9c, 0x41, 0x6f, 255}, // pink
}
