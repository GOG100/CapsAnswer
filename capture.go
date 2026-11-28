package main

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"unsafe"
)

var errNoScreen = errors.New("screen capture failed")

func grabScreenJPEG(maxWidth, quality int) ([]byte, error) {
	x, _, _ := procGetSystemMetrics.Call(SM_XVIRTUALSCREEN)
	y, _, _ := procGetSystemMetrics.Call(SM_YVIRTUALSCREEN)
	w, _, _ := procGetSystemMetrics.Call(SM_CXVIRTUALSCREEN)
	h, _, _ := procGetSystemMetrics.Call(SM_CYVIRTUALSCREEN)
	if w == 0 || h == 0 {
		return nil, errNoScreen
	}

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return nil, errNoScreen
	}
	defer procReleaseDC.Call(0, screenDC)

	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	defer procDeleteDC.Call(memDC)
	bmp, _, _ := procCreateCompatibleBitmap.Call(screenDC, w, h)
	defer procDeleteObject.Call(bmp)
	procSelectObject.Call(memDC, bmp)
	procBitBlt.Call(memDC, 0, 0, w, h, screenDC, x, y, SRCCOPY)

	bi := BITMAPINFO{}
	bi.Header.Size = uint32(unsafe.Sizeof(BITMAPINFOHEADER{}))
	bi.Header.Width = int32(w)
	bi.Header.Height = -int32(h)
	bi.Header.Planes = 1
	bi.Header.BitCount = 32
	bi.Header.Compression = BI_RGB

	buf := make([]byte, int(w)*int(h)*4)
	if r, _, _ := procGetDIBits.Call(memDC, bmp, 0, h,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), DIB_RGB_COLORS); r == 0 {
		return nil, errNoScreen
	}

	img := &image.RGBA{
		Pix:    make([]byte, int(w)*int(h)*4),
		Stride: int(w) * 4,
		Rect:   image.Rect(0, 0, int(w), int(h)),
	}
	for i := 0; i < int(w)*int(h); i++ {
		img.Pix[i*4] = buf[i*4+2]
		img.Pix[i*4+1] = buf[i*4+1]
		img.Pix[i*4+2] = buf[i*4]
		img.Pix[i*4+3] = 255
	}

	out := img
	if int(w) > maxWidth {
		out = shrink(img, maxWidth)
	}

	var bb bytes.Buffer
	if err := jpeg.Encode(&bb, out, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return bb.Bytes(), nil
}

func shrink(src *image.RGBA, maxWidth int) *image.RGBA {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	dw := maxWidth
	dh := sh * dw / sw
	if dh < 1 {
		dh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for dy := 0; dy < dh; dy++ {
		sy0 := dy * sh / dh
		sy1 := (dy + 1) * sh / dh
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		for dx := 0; dx < dw; dx++ {
			sx0 := dx * sw / dw
			sx1 := (dx + 1) * sw / dw
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			var r, g, b, n int
			for sy := sy0; sy < sy1; sy++ {
				row := src.Pix[sy*src.Stride:]
				for sx := sx0; sx < sx1; sx++ {
					r += int(row[sx*4])
					g += int(row[sx*4+1])
					b += int(row[sx*4+2])
					n++
				}
			}
			if n == 0 {
				n = 1
			}
			o := dst.Pix[dy*dst.Stride+dx*4:]
			o[0], o[1], o[2], o[3] = uint8(r/n), uint8(g/n), uint8(b/n), 255
		}
	}
	return dst
}
