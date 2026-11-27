package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"testing"
)

func TestDecodeIcon(t *testing.T) {
	var p bytes.Buffer
	png.Encode(&p, image.NewRGBA(image.Rect(0, 0, 16, 16)))
	if decodeIcon(p.Bytes()) == nil {
		t.Fatal("plain PNG not decoded")
	}
	// .ico with one PNG entry
	ico := make([]byte, 22)
	binary.LittleEndian.PutUint16(ico[2:], 1)
	binary.LittleEndian.PutUint16(ico[4:], 1)
	ico[6] = 16
	binary.LittleEndian.PutUint32(ico[6+8:], uint32(p.Len()))
	binary.LittleEndian.PutUint32(ico[6+12:], 22)
	if decodeIcon(append(ico, p.Bytes()...)) == nil {
		t.Fatal("PNG-in-ICO not decoded")
	}
	if decodeIcon([]byte("<html>not an icon</html>")) != nil {
		t.Fatal("HTML decoded as icon")
	}
	// A classic BMP .ico goes through Windows.
	if b, err := os.ReadFile(`C:\Program Files\Git\mingw64\share\git\git-for-windows.ico`); err == nil {
		if im := decodeIcon(b); im == nil {
			t.Fatal("real .ico not decoded")
		}
	}
}
