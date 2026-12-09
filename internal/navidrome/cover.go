package navidrome

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/url"
	"strconv"
)

const (
	coverSide      = 256
	maxCoverBytes  = 4 << 20
	maxCoverPixels = 4 << 20
	maxCoverSide   = 4096
)

func (c *Client) Cover(ctx context.Context, id string) (image.Image, error) {
	if id == "" {
		return nil, errors.New("no cover art")
	}
	r, err := c.get(ctx, "getCoverArt", url.Values{"id": {id}, "size": {strconv.Itoa(coverSide)}})
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.ContentLength > maxCoverBytes {
		return nil, errors.New("cover image is too large")
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, maxCoverBytes+1))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("could not read cover image")
	}
	if len(data) > maxCoverBytes {
		return nil, errors.New("cover image is too large")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("invalid cover image")
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxCoverSide || cfg.Height > maxCoverSide || cfg.Width*cfg.Height > maxCoverPixels {
		return nil, errors.New("cover dimensions are too large")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("could not decode cover image")
	}
	return coverThumbnail(ctx, img)
}

// Most servers apply the requested size. If a server sends the original,
// average its pixels into a thumbnail before handing it to the UI cache.
func coverThumbnail(ctx context.Context, img image.Image) (image.Image, error) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	longest := max(w, h)
	if longest <= coverSide {
		return img, nil
	}
	width := max(1, w*coverSide/longest)
	height := max(1, h*coverSide/longest)
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		top, bottom := bounds.Min.Y+y*h/height, bounds.Min.Y+(y+1)*h/height
		for x := range width {
			left, right := bounds.Min.X+x*w/width, bounds.Min.X+(x+1)*w/width
			var r, g, b, a uint64
			for sy := top; sy < bottom; sy++ {
				for sx := left; sx < right; sx++ {
					cr, cg, cb, ca := img.At(sx, sy).RGBA()
					r += uint64(cr)
					g += uint64(cg)
					b += uint64(cb)
					a += uint64(ca)
				}
			}
			divisor := uint64((bottom-top)*(right-left)) * 257
			out.SetRGBA(x, y, color.RGBA{R: uint8(r / divisor), G: uint8(g / divisor), B: uint8(b / divisor), A: uint8(a / divisor)})
		}
	}
	return out, nil
}
