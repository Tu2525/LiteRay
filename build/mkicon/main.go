// mkicon writes build/literay.ico (PNG-in-ICO, sizes 16..256).
package main

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"os"

	"literay/internal/icon"
)

func main() {
	sizes := []int{16, 24, 32, 48, 64, 256}
	var imgs [][]byte
	for _, s := range sizes {
		var b bytes.Buffer
		png.Encode(&b, icon.Draw(s, icon.On))
		imgs = append(imgs, b.Bytes())
	}
	var out bytes.Buffer
	binary.Write(&out, binary.LittleEndian, []uint16{0, 1, uint16(len(sizes))})
	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		dim := byte(s)
		if s == 256 {
			dim = 0
		}
		out.Write([]byte{dim, dim, 0, 0})
		binary.Write(&out, binary.LittleEndian, []uint16{1, 32})
		binary.Write(&out, binary.LittleEndian, []uint32{uint32(len(imgs[i])), uint32(offset)})
		offset += len(imgs[i])
	}
	for _, b := range imgs {
		out.Write(b)
	}
	if err := os.WriteFile(os.Args[1], out.Bytes(), 0o644); err != nil {
		panic(err)
	}
}
