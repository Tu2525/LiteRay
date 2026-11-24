package core

import tun "github.com/sagernet/sing-tun"

// DefaultRingKB is LiteRay's wintun ring size per direction.
const DefaultRingKB = 2048 // measured: same speed as upstream 8 MiB, ~12 MB less RAM

// SetRing sets the wintun ring size used by the next TUN start. Invalid
// sizes (not a power of two in 128 KiB..64 MiB) fall back to the default.
func SetRing(kb int) {
	if kb < 128 || kb > 65536 || kb&(kb-1) != 0 {
		kb = DefaultRingKB
	}
	tun.WintunRingCapacity = uint32(kb) << 10
}
