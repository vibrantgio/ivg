package raster

import "image/color"

// It could be used in the future to extract the gradient configuration of a
// source image and have it generated on the GPU.
type GradientConfig interface {
	// 0 is a linear gradient and 1 is a radial gradient.
	GradientShape() int
	// 0 is 'none', 1 is 'pad', 2 is 'reflect' and 3 is 'repeat'.
	SpreadMethod() int
	StopColors() []color.RGBA
	StopOffsets() []float64
	// The pixel space to gradient space affine transformation matrix:
	// | a b c |
	// | d e f |
	Transform() (a, b, c, d, e, f float64)
}
