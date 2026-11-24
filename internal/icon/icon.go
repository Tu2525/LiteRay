// Package icon draws LiteRay's icons in code (no image assets needed).
package icon

import (
	"image"
	"image/color"
	"math"
)

var (
	Off = color.RGBA{0x8a, 0x8f, 0x98, 0xff} // disconnected: gray
	On  = color.RGBA{0x1f, 0xb3, 0x6b, 0xff} // connected: green
)

// Draw renders a disc with a white "ray" ring, antialiased, at size px.
func Draw(size int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	cx, cy := float64(size)/2, float64(size)/2
	r := float64(size)/2 - 0.5
	ringOuter, ringInner := r*0.62, r*0.40
	dot := r * 0.18
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			a := clamp(r - d + 0.5)
			if a <= 0 {
				continue
			}
			col := c
			// white ring and center dot
			w := math.Max(clamp(math.Min(ringOuter-d, d-ringInner)+0.5), clamp(dot-d+0.5))
			col = mix(col, color.RGBA{255, 255, 255, 255}, w)
			img.SetRGBA(x, y, color.RGBA{
				uint8(float64(col.R) * a), uint8(float64(col.G) * a), uint8(float64(col.B) * a), uint8(255 * a),
			})
		}
	}
	return img
}

func clamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func mix(a, b color.RGBA, t float64) color.RGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 255}
}
