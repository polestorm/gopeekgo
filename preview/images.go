package preview

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	gomdgo "github.com/polestorm/gomdgo/markdown"
)

// A Quick Look preview built from data cannot load a file next to the document, so a local image is read
// while the page is built and written into it as a data: URL (ADR 0009). The limits keep a page with many or
// huge pictures from growing without end; an image past them keeps its address, as before.
const (
	maxImage  = 16 << 20 // bytes of one image file
	maxImages = 64 << 20 // bytes of all image files of one page
)

// images embeds the local images of one document whose directory is dir.
type images struct {
	dir   string
	total int
}

// source is the gomdgo.ImageFunc of the page. It never fails: an image that cannot be read, is too large or
// is not a picture keeps its address, which the preview then shows as a missing image.
func (m *images) source(img gomdgo.Image) (string, error) {
	path, ok := localPath(img.Destination)
	if !ok {
		return "", nil
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(m.dir, path)
	}
	data, ok := readImage(path, min(maxImage, maxImages-m.total))
	if !ok {
		return "", nil
	}
	kind := imageType(data, path)
	if kind == "" {
		return "", nil
	}
	m.total += len(data)
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// localPath returns the file path of an image destination, or false when the destination is an address with
// a scheme (https:, data:, file: and the like) or of another host (//host/...). A query or fragment is left
// out and percent escapes are decoded, as a browser would before it asked for the file.
func localPath(dest string) (string, bool) {
	if dest == "" || strings.HasPrefix(dest, "//") {
		return "", false
	}
	if i := strings.IndexAny(dest, ":/?#"); i >= 0 && dest[i] == ':' {
		return "", false
	}
	if i := strings.IndexAny(dest, "?#"); i >= 0 {
		dest = dest[:i]
	}
	if decoded, err := url.PathUnescape(dest); err == nil {
		dest = decoded
	}
	if dest == "" {
		return "", false
	}
	return filepath.FromSlash(dest), true
}

// readImage reads a regular file of at most limit bytes.
func readImage(path string, limit int) ([]byte, bool) {
	if limit <= 0 {
		return nil, false
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > int64(limit) {
		return nil, false
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil || len(data) > limit {
		return nil, false
	}
	return data, true
}

// imageType returns the media type of a picture WebKit shows, recognised by its first bytes, or "" for any
// other file: a document cannot turn a text file or a key next to it into part of the page. SVG has no fixed
// first bytes, so it needs the .svg extension and an <svg element near the start; in an image element an
// SVG runs no script and loads nothing.
func imageType(data []byte, path string) string {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(data, []byte("\xff\xd8\xff")):
		return "image/jpeg"
	case bytes.HasPrefix(data, []byte("GIF87a")), bytes.HasPrefix(data, []byte("GIF89a")):
		return "image/gif"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp"
	case bytes.HasPrefix(data, []byte("BM")) && len(data) > 14:
		return "image/bmp"
	case bytes.HasPrefix(data, []byte("II*\x00")), bytes.HasPrefix(data, []byte("MM\x00*")):
		return "image/tiff"
	case len(data) >= 12 && string(data[4:8]) == "ftyp":
		switch string(data[8:12]) {
		case "avif", "avis":
			return "image/avif"
		case "heic", "heix", "mif1":
			return "image/heic"
		}
	case strings.EqualFold(filepath.Ext(path), ".svg"):
		if bytes.Contains(data[:min(len(data), 4096)], []byte("<svg")) {
			return "image/svg+xml"
		}
	}
	return ""
}
