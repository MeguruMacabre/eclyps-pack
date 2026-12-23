package main

import (
	"encoding/binary"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"path/filepath"
)

func writeBMP(name string, w, h int) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(y) / float64(h)
			v := math.Max(0, 1-math.Hypot((float64(x)-float64(w)*.2)/float64(w), (float64(y)-float64(h)*.75)/float64(h)))
			c := color.RGBA{uint8(26 + 30*v), uint8(27 + 7*v), uint8(39 + 19*v), 255}
			// stylised eclipse ring
			cx, cy := float64(w)*.5, float64(h)*.45
			rad := float64(h) * .19
			if w < h {
				rad = float64(w) * .31
			}
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if d > rad*.9 && d < rad && float64(x)-cx+float64(y)-cy < rad*.8 {
				c = color.RGBA{226, 162, 200, 255}
			}
			if int(t*float64(h)) == h-1 {
				c = color.RGBA{226, 162, 200, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	stride := (w*3 + 3) &^ 3
	buf := make([]byte, 54+stride*h)
	copy(buf, "BM")
	binary.LittleEndian.PutUint32(buf[2:], uint32(len(buf)))
	binary.LittleEndian.PutUint32(buf[10:], 54)
	binary.LittleEndian.PutUint32(buf[14:], 40)
	binary.LittleEndian.PutUint32(buf[18:], uint32(w))
	binary.LittleEndian.PutUint32(buf[22:], uint32(h))
	binary.LittleEndian.PutUint16(buf[26:], 1)
	binary.LittleEndian.PutUint16(buf[28:], 24)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.RGBAAt(x, h-y-1)
			i := 54 + y*stride + x*3
			buf[i] = c.B
			buf[i+1] = c.G
			buf[i+2] = c.R
		}
	}
	if err := os.WriteFile(name, buf, 0644); err != nil {
		log.Fatal(err)
	}
}
func main() {
	dir := os.Args[1]
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatal(err)
	}
	writeBMP(filepath.Join(dir, "header.bmp"), 150, 57)
	writeBMP(filepath.Join(dir, "sidebar.bmp"), 164, 314)
}
