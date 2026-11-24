package tun

// WintunRingCapacity is the size of each wintun packet ring (send and
// receive). Upstream hardcodes 0x800000 (8 MiB); LiteRay patches it to be
// settable because the rings stay resident for as long as the TUN is up.
// Must be a power of two between 128 KiB and 64 MiB.
var WintunRingCapacity uint32 = 0x800000
