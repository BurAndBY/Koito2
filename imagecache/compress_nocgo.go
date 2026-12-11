//go:build !cgo || windows

package imagecache

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

func compressImage(size ImageSize, data io.Reader) (io.Reader, error) {
	imgBytes, err := io.ReadAll(data)
	if err != nil {
		return nil, fmt.Errorf("compressImage: io.ReadAll: %w", err)
	}

	src, format, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		return nil, fmt.Errorf("compressImage: image.Decode: %w", err)
	}

	bounds := src.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, fmt.Errorf("compressImage: invalid image dimensions %dx%d", srcW, srcH)
	}

	var dst *image.RGBA
	px := size.Width()

	if size == ImageSizeBanner {
		targetW := min(srcW, px)
		targetH := max(1, int(float64(srcH)*float64(targetW)/float64(srcW)))
		dst = image.NewRGBA(image.Rect(0, 0, targetW, targetH))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	} else {
		// Center-crop to square
		cropSide := min(srcW, srcH)
		offsetX := bounds.Min.X + (srcW-cropSide)/2
		offsetY := bounds.Min.Y + (srcH-cropSide)/2
		cropRect := image.Rect(offsetX, offsetY, offsetX+cropSide, offsetY+cropSide)

		targetPx := px
		if size == ImageSizeSource {
			targetPx = min(cropSide, ImageSizeSource.Width())
		}
		if targetPx <= 0 {
			targetPx = cropSide
		}

		dst = image.NewRGBA(image.Rect(0, 0, targetPx, targetPx))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, cropRect, draw.Over, nil)
	}

	var out bytes.Buffer
	if format == "png" || format == "gif" {
		if err := png.Encode(&out, dst); err != nil {
			return nil, fmt.Errorf("compressImage: png.Encode: %w", err)
		}
	} else {
		quality := 85
		if size == ImageSizeSource {
			quality = 95
		} else if size == ImageSizeBanner {
			quality = 88
		}
		if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: quality}); err != nil {
			return nil, fmt.Errorf("compressImage: jpeg.Encode: %w", err)
		}
	}

	return bytes.NewReader(out.Bytes()), nil
}
