//go:build cgo && !windows

package imagecache

import (
	"bytes"
	"fmt"
	"io"

	"github.com/h2non/bimg"
)

func compressImage(size ImageSize, data io.Reader) (io.Reader, error) {
	imgBytes, err := io.ReadAll(data)
	if err != nil {
		return nil, fmt.Errorf("compressImage: io.ReadAll: %w", err)
	}
	px := size.Width()

	if size == ImageSizeBanner {
		ogsize, err := bimg.Size(imgBytes)
		if err != nil {
			return nil, fmt.Errorf("compressImage: bimg.Size: %w", err)
		}
		targetW := min(ogsize.Width, px)
		if targetW <= 0 {
			targetW = px
		}
		imgBytes, err = bimg.NewImage(imgBytes).Process(bimg.Options{
			Width:         targetW,
			Quality:       88,
			StripMetadata: true,
			Type:          bimg.WEBP,
		})
		if err != nil {
			return nil, fmt.Errorf("compressImage: bimg.NewImage: %w", err)
		}
		if len(imgBytes) == 0 {
			return nil, fmt.Errorf("compressImage: failed to compress banner image")
		}
		return bytes.NewReader(imgBytes), nil
	}

	if size == ImageSizeSource {
		ogsize, err := bimg.Size(imgBytes)
		if err != nil {
			return nil, fmt.Errorf("compressImage: bimg.Size: %w", err)
		}
		tmpx := min(ogsize.Width, ogsize.Height)
		px = min(tmpx, ImageSizeSource.Width())
	}

	quality := 85
	if size == ImageSizeSource {
		quality = 100
	}

	imgBytes, err = bimg.NewImage(imgBytes).Process(bimg.Options{
		Width:         px,
		Height:        px,
		Crop:          true,
		Quality:       quality,
		StripMetadata: true,
		Type:          bimg.WEBP,
	})
	if err != nil {
		return nil, fmt.Errorf("compressImage: bimg.NewImage: %w", err)
	}
	if len(imgBytes) == 0 {
		return nil, fmt.Errorf("compressImage: failed to compress image: %w", err)
	}
	return bytes.NewReader(imgBytes), nil
}
