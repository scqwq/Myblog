package avatar

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg" // Register the JPEG decoder.
	"image/png"
	"os"
	"path/filepath"
	"regexp"
)

const MaxBytes = 900 * 1024

var (
	ErrImage   = errors.New("请选择有效的 PNG 或 JPEG 图片，尺寸最大 4096 像素。")
	ErrBusy    = errors.New("头像处理繁忙，请稍后重试。")
	keyPattern = regexp.MustCompile("^[0-9a-f]{32}$")
	imageSlots = make(chan struct{}, 2)
)

type Store string

func URL(key string) string {
	if key == "" {
		return ""
	}
	return "/api/avatars/" + key
}

func (s Store) Save(data []byte) (string, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") ||
		config.Width < 1 || config.Height < 1 || config.Width > 4096 || config.Height > 4096 {
		return "", ErrImage
	}
	select {
	case imageSlots <- struct{}{}:
		defer func() { <-imageSlots }()
	default:
		return "", ErrBusy
	}
	original, _, err := image.Decode(bytes.NewReader(data))
	if err != nil || original.Bounds().Dx() != config.Width || original.Bounds().Dy() != config.Height {
		return "", ErrImage
	}
	side := min(config.Width, config.Height)
	size := min(320, side)
	cropped := image.NewNRGBA(image.Rect(0, 0, size, size))
	x0 := original.Bounds().Min.X + (config.Width-side)/2
	y0 := original.Bounds().Min.Y + (config.Height-side)/2
	for y := range size {
		for x := range size {
			cropped.Set(x, y, original.At(x0+(2*x+1)*side/(2*size), y0+(2*y+1)*side/(2*size)))
		}
	}
	if err := os.MkdirAll(string(s), 0700); err != nil {
		return "", err
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	key := hex.EncodeToString(id[:])
	file, err := os.OpenFile(s.path(key), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	encodeErr := png.Encode(file, cropped)
	if err := errors.Join(encodeErr, file.Close()); err != nil {
		s.Remove(key)
		return "", err
	}
	return key, nil
}

func (s Store) Open(key string) (*os.File, error) {
	if !keyPattern.MatchString(key) {
		return nil, os.ErrNotExist
	}
	return os.Open(s.path(key))
}

func (s Store) Remove(key string) {
	if keyPattern.MatchString(key) {
		_ = os.Remove(s.path(key))
	}
}

func (s Store) path(key string) string {
	return filepath.Join(string(s), key+".png")
}
