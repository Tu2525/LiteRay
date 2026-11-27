package main

// Website icons for the Websites page: fetched from the site itself (no
// third-party favicon service), cached in <dataDir>\favicons.

import (
	"bytes"
	"encoding/binary"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
	"unsafe"

	"literay/internal/update"
)

var (
	favMu                     sync.Mutex
	favCache                  = map[string]image.Image{} // nil value = fetched, no icon
	favPending                = map[string]bool{}
	pCreateIconFromResourceEx = user32.NewProc("CreateIconFromResourceEx")
)

// siteIcon returns the cached icon for domain, or nil while it is loading
// (onLoad runs once it is ready) or when the site has none.
func (a *App) siteIcon(domain string, onLoad func()) image.Image {
	favMu.Lock()
	defer favMu.Unlock()
	if im, ok := favCache[domain]; ok {
		return im
	}
	if !favPending[domain] {
		favPending[domain] = true
		go func() {
			im := a.loadFavicon(domain)
			favMu.Lock()
			favCache[domain] = im
			delete(favPending, domain)
			favMu.Unlock()
			onLoad()
		}()
	}
	return nil
}

func (a *App) loadFavicon(domain string) image.Image {
	file := filepath.Join(a.dataDir, "favicons", domain)
	if b, err := os.ReadFile(file); err == nil {
		return decodeIcon(b)
	}
	b := fetchFavicon(domain)
	if decodeIcon(b) == nil {
		return nil // not cached on disk, so a failure is retried next launch
	}
	os.MkdirAll(filepath.Dir(file), 0o755)
	os.WriteFile(file, b, 0o644)
	return decodeIcon(b)
}

var iconLink = regexp.MustCompile(`(?i)<link[^>]+rel=["']?(?:shortcut )?icon["']?[^>]*>`)
var hrefAttr = regexp.MustCompile(`(?i)href=["']?([^"' >]+)`)

// fetchFavicon tries /favicon.ico, then the <link rel="icon"> on the home page.
// shortcut: regexp HTML scan misses icons added by scripts; fine for most sites.
func fetchFavicon(domain string) []byte {
	c := &http.Client{Timeout: 10 * time.Second}
	get := func(u string) []byte {
		req, err := http.NewRequest("GET", u, nil)
		if err != nil {
			return nil
		}
		req.Header.Set("User-Agent", "LiteRay/"+version+" (+https://github.com/"+update.Repo+")") // some sites (Wikipedia) reject Go's default
		resp, err := c.Do(req)
		if err != nil {
			return nil
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return b
	}
	home := "https://" + domain + "/"
	if b := get(home + "favicon.ico"); decodeIcon(b) != nil {
		return b
	}
	tag := iconLink.Find(get(home))
	m := hrefAttr.FindSubmatch(tag)
	if m == nil {
		return nil
	}
	base, _ := url.Parse(home)
	ref, err := url.Parse(string(m[1]))
	if err != nil {
		return nil
	}
	return get(base.ResolveReference(ref).String())
}

// decodeIcon reads PNG/JPEG/GIF directly and .ico files via Windows.
func decodeIcon(b []byte) image.Image {
	if len(b) < 6 {
		return nil
	}
	if im, _, err := image.Decode(bytes.NewReader(b)); err == nil {
		return im
	}
	if binary.LittleEndian.Uint16(b[0:]) != 0 || binary.LittleEndian.Uint16(b[2:]) != 1 {
		return nil // not an .ico (SVG icons aren't supported)
	}
	// Pick the largest image in the .ico directory.
	n := int(binary.LittleEndian.Uint16(b[4:]))
	best, bestW := -1, 0
	for i := 0; i < n && 6+16*(i+1) <= len(b); i++ {
		w := int(b[6+16*i])
		if w == 0 {
			w = 256
		}
		if w > bestW {
			best, bestW = i, w
		}
	}
	if best < 0 {
		return nil
	}
	e := b[6+16*best:]
	size, off := binary.LittleEndian.Uint32(e[8:]), binary.LittleEndian.Uint32(e[12:])
	if size == 0 || uint64(off)+uint64(size) > uint64(len(b)) {
		return nil
	}
	data := b[off : off+size]
	if im, _, err := image.Decode(bytes.NewReader(data)); err == nil {
		return im // PNG-compressed entry
	}
	h, _, _ := pCreateIconFromResourceEx.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(size), 1, 0x00030000, 64, 64, 0)
	if h == 0 {
		return nil
	}
	defer pDestroyIcon.Call(h)
	return iconToImage(h, 64)
}
