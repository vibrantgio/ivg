// SPDX-License-Identifier: Unlicense OR MIT

package img

import (
	"image"
	"image/draw"

	"golang.org/x/image/vector"
)

// The dst image normally passed to a call of Draw is set as a field so Draw
// does not have to take it as a parameter.
type Rasterizer struct {
	vector.Rasterizer

	Dst draw.Image

	// It is used for the next call to the Draw method only. After that call
	// finishes, DrawOp is set to draw.Over.
	DrawOp draw.Op
}

func NewRasterizer(dst draw.Image) *Rasterizer {
	r := &Rasterizer{Dst: dst}
	s := dst.Bounds().Size()
	r.Rasterizer.Reset(s.X, s.Y)
	return r
}

func (z *Rasterizer) Draw(r image.Rectangle, src image.Image, sp image.Point) {
	z.Rasterizer.DrawOp = z.DrawOp
	z.Rasterizer.Draw(z.Dst, r, src, sp)
	z.DrawOp = draw.Over
}
