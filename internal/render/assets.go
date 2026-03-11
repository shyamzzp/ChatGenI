package render

import (
	"image"
	"image/color"
	imagedraw "image/draw"
	"os"

	_ "image/jpeg"
	_ "image/png"

	xdraw "golang.org/x/image/draw"
)

func loadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	return img, err
}

func drawImageCover(dst *image.RGBA, rect image.Rectangle, src image.Image) {
	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()
	dstW := rect.Dx()
	dstH := rect.Dy()

	if srcW == 0 || srcH == 0 || dstW == 0 || dstH == 0 {
		return
	}

	srcAspect := float64(srcW) / float64(srcH)
	dstAspect := float64(dstW) / float64(dstH)

	crop := srcBounds
	if srcAspect > dstAspect {
		newW := int(float64(srcH) * dstAspect)
		offset := (srcW - newW) / 2
		crop = image.Rect(srcBounds.Min.X+offset, srcBounds.Min.Y, srcBounds.Min.X+offset+newW, srcBounds.Max.Y)
	} else {
		newH := int(float64(srcW) / dstAspect)
		offset := (srcH - newH) / 2
		crop = image.Rect(srcBounds.Min.X, srcBounds.Min.Y+offset, srcBounds.Max.X, srcBounds.Min.Y+offset+newH)
	}

	xdraw.CatmullRom.Scale(dst, rect, src, crop, xdraw.Over, nil)
}

func drawCircularImage(dst *image.RGBA, rect image.Rectangle, src image.Image) {
	scaled := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	drawImageCover(scaled, scaled.Bounds(), src)

	centerX := rect.Min.X + rect.Dx()/2
	centerY := rect.Min.Y + rect.Dy()/2
	radius := min(rect.Dx(), rect.Dy()) / 2

	for y := 0; y < rect.Dy(); y++ {
		for x := 0; x < rect.Dx(); x++ {
			dstX := rect.Min.X + x
			dstY := rect.Min.Y + y
			dx := dstX - centerX
			dy := dstY - centerY
			if dx*dx+dy*dy <= radius*radius {
				dst.Set(dstX, dstY, scaled.At(x, y))
			}
		}
	}

	drawCircleOutline(dst, centerX, centerY, radius, color.White)
}

func drawCircleOutline(dst *image.RGBA, centerX, centerY, radius int, clr color.Color) {
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			d := x*x + y*y
			if d <= radius*radius && d >= (radius-2)*(radius-2) {
				px := centerX + x
				py := centerY + y
				if image.Pt(px, py).In(dst.Bounds()) {
					dst.Set(px, py, clr)
				}
			}
		}
	}
}

func overlayRect(dst *image.RGBA, rect image.Rectangle, clr color.Color) {
	imagedraw.Draw(dst, rect, image.NewUniform(clr), image.Point{}, imagedraw.Over)
}

func overlayRoundedRect(dst *image.RGBA, rect image.Rectangle, radius int, clr color.Color) {
	if rect.Empty() {
		return
	}

	mask := image.NewAlpha(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	maskBounds := mask.Bounds()
	for y := maskBounds.Min.Y; y < maskBounds.Max.Y; y++ {
		for x := maskBounds.Min.X; x < maskBounds.Max.X; x++ {
			if insideRoundedRect(maskBounds, x, y, radius) {
				mask.SetAlpha(x, y, color.Alpha{A: 255})
			}
		}
	}

	imagedraw.DrawMask(dst, rect, image.NewUniform(clr), image.Point{}, mask, image.Point{}, imagedraw.Over)
}

func drawRoundedImage(dst *image.RGBA, rect image.Rectangle, src image.Image, radius int) {
	if rect.Empty() {
		return
	}

	scaled := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	drawImageCover(scaled, scaled.Bounds(), src)

	mask := image.NewAlpha(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	maskBounds := mask.Bounds()
	for y := maskBounds.Min.Y; y < maskBounds.Max.Y; y++ {
		for x := maskBounds.Min.X; x < maskBounds.Max.X; x++ {
			if insideRoundedRect(maskBounds, x, y, radius) {
				mask.SetAlpha(x, y, color.Alpha{A: 255})
			}
		}
	}

	imagedraw.DrawMask(dst, rect, scaled, image.Point{}, mask, image.Point{}, imagedraw.Over)
}
