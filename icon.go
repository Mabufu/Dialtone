package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
)

const iconSize = 96

// Windows draws icons differently for legacy AND masks and 32-bit alpha.
// Rendering against black and white recovers transparency for both formats.
// The black rendering already contains premultiplied color in BGRA order.
func iconPNG(black, white []byte) string {
	img := image.NewRGBA(image.Rect(0, 0, iconSize, iconSize))
	if len(black) != len(img.Pix) || len(white) != len(img.Pix) {
		return ""
	}
	visible := false
	for i := 0; i < len(black); i += 4 {
		r, g, b := black[i+2], black[i+1], black[i]
		alpha := max(int(r), int(g), int(b), min(255, 255+int(g)-int(white[i+1])))
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = r, g, b, byte(alpha)
		if alpha > 0 {
			visible = true
		}
	}
	if !visible {
		return ""
	}
	var buf bytes.Buffer
	if png.Encode(&buf, img) != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}
