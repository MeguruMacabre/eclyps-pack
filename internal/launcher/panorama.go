package launcher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var captureName = regexp.MustCompile(`^capture-[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

type capturedView struct {
	Pitch float64 `json:"pitch"`
	FOV   float64 `json:"fov"`
}

func (s *Service) Panorama(ctx context.Context, id string) (string, error) {
	dir, err := s.PackDirectory(id)
	if err != nil {
		return "", err
	}
	for _, rel := range []string{"immersivepanoramas", "config/immersivepanoramas/panorama"} {
		root, err := os.OpenRoot(dir)
		if err != nil {
			return "", err
		}
		data, err := readPanorama(ctx, root, filepath.FromSlash(rel))
		root.Close()
		if err == nil {
			return pngData(data)
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	return "", nil
}

func readLimited(root *os.Root, name string, max int64) ([]byte, error) {
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > max {
		return nil, fmt.Errorf("invalid panorama file")
	}
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(data)) > max {
		return nil, fmt.Errorf("invalid panorama file")
	}
	return data, nil
}

func readPanorama(ctx context.Context, root *os.Root, dir string) ([]byte, error) {
	if marker, err := readLimited(root, filepath.Join(dir, "current"), 128); err == nil {
		name := strings.TrimSpace(string(marker))
		if !captureName.MatchString(name) {
			return nil, fmt.Errorf("invalid panorama capture reference")
		}
		dir = filepath.Join(dir, name)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	view := capturedView{FOV: 70}
	if data, err := readLimited(root, filepath.Join(dir, "view.json"), 16384); err == nil {
		_ = json.Unmarshal(data, &view)
	}
	if math.Abs(view.Pitch) > 90 || math.IsNaN(view.Pitch) {
		view.Pitch = 0
	}
	if view.FOV < 30 || view.FOV > 110 || math.IsNaN(view.FOV) {
		view.FOV = 70
	}
	var faces [6]image.Image
	for i := range faces {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, err := readLimited(root, filepath.Join(dir, fmt.Sprintf("panorama_%d.png", i)), 24<<20)
		if err != nil {
			return nil, err
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width != cfg.Height || cfg.Width < 1 || cfg.Width > 2048 {
			return nil, fmt.Errorf("invalid panorama face")
		}
		faces[i], err = png.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
	}
	return renderPanorama(ctx, faces, view)
}

func renderPanorama(ctx context.Context, faces [6]image.Image, view capturedView) ([]byte, error) {
	const width, height = 1280, 720
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	pitch := -view.Pitch * math.Pi / 180
	sin, cos := math.Sincos(pitch)
	fov := math.Tan(view.FOV * math.Pi / 360)
	for row := range height {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		v := (1 - 2*(float64(row)+0.5)/height) * fov
		for col := range width {
			x := (2*(float64(col)+0.5)/width - 1) * fov * width / height
			y, z := sin+v*cos, cos-v*sin
			face, u, w := cubeCoordinates(x, y, z)
			bounds := faces[face].Bounds()
			px := min(bounds.Dx()-1, max(0, int((u+1)*0.5*float64(bounds.Dx()))))
			py := min(bounds.Dy()-1, max(0, int((1-w)*0.5*float64(bounds.Dy()))))
			out.Set(col, row, faces[face].At(bounds.Min.X+px, bounds.Min.Y+py))
		}
	}
	var buffer bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&buffer, out); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func cubeCoordinates(x, y, z float64) (int, float64, float64) {
	ax, ay, az := math.Abs(x), math.Abs(y), math.Abs(z)
	if az >= ax && az >= ay {
		if z >= 0 {
			return 0, x / az, y / az
		}
		return 2, -x / az, y / az
	}
	if ax >= ay {
		if x >= 0 {
			return 1, -z / ax, y / ax
		}
		return 3, z / ax, y / ax
	}
	if y >= 0 {
		return 4, x / ay, -z / ay
	}
	return 5, x / ay, z / ay
}

type PanoramaCapture struct {
	Faces []string
	Pitch float64
	FOV   float64
}

func (s *Service) PanoramaFaces(ctx context.Context, id string) (PanoramaCapture, error) {
	dir, err := s.PackDirectory(id)
	if err != nil {
		return PanoramaCapture{}, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return PanoramaCapture{}, err
	}
	defer root.Close()
	for _, rel := range []string{"immersivepanoramas", "config/immersivepanoramas/panorama"} {
		dir := filepath.FromSlash(rel)
		if marker, err := readLimited(root, filepath.Join(dir, "current"), 128); err == nil {
			name := strings.TrimSpace(string(marker))
			if !captureName.MatchString(name) {
				continue
			}
			dir = filepath.Join(dir, name)
		}
		view := capturedView{FOV: 70}
		if data, err := readLimited(root, filepath.Join(dir, "view.json"), 16384); err == nil {
			_ = json.Unmarshal(data, &view)
		}
		if math.Abs(view.Pitch) > 90 || math.IsNaN(view.Pitch) {
			view.Pitch = 0
		}
		if view.FOV < 30 || view.FOV > 110 || math.IsNaN(view.FOV) {
			view.FOV = 70
		}
		result := PanoramaCapture{Pitch: view.Pitch, FOV: view.FOV, Faces: []string{}}
		for i := range 6 {
			if err := ctx.Err(); err != nil {
				return PanoramaCapture{}, err
			}
			data, err := readLimited(root, filepath.Join(dir, fmt.Sprintf("panorama_%d.png", i)), 12<<20)
			if err != nil {
				break
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil || cfg.Width != cfg.Height || cfg.Width < 1 || cfg.Width > 2048 {
				break
			}
			encoded, err := pngData(data)
			if err != nil {
				break
			}
			result.Faces = append(result.Faces, encoded)
		}
		if len(result.Faces) == 6 {
			return result, nil
		}
	}
	return PanoramaCapture{}, nil
}
