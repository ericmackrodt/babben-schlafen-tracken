//go:build ignore

package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func main() {
	const size = 192
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	cx, cy := float64(size)/2, float64(size)/2
	outer := cx - 4 // outer circle radius

	// Night sky background circle
	bg := color.RGBA{5, 8, 20, 255}
	moon := color.RGBA{245, 200, 60, 255}

	// Crescent cut-out circle: offset upper-right
	cutX := cx + outer*0.28
	cutY := cy - outer*0.08
	cutR := outer * 0.76

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			distOuter := math.Sqrt(dx*dx + dy*dy)

			if distOuter > outer {
				continue // outside background circle — transparent
			}

			dxc := float64(x) - cutX
			dyc := float64(y) - cutY
			distCut := math.Sqrt(dxc*dxc + dyc*dyc)

			if distCut <= cutR {
				// Inside cut-out: draw background (shadow side of moon)
				img.Set(x, y, bg)
			} else {
				// Outside cut-out but inside outer: lit part of moon
				img.Set(x, y, moon)
			}
		}
	}

	f, err := os.Create("static/favicon.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	png.Encode(f, img)
}
