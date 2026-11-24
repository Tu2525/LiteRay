package core

import (
	"net"

	"golang.org/x/sys/windows"
)

// Counters reads total bytes through the TUN adapter. Upload is what apps
// send into the TUN (adapter "out"), download is what comes back ("in").
func Counters() (up, down uint64, ok bool) {
	ifc, err := net.InterfaceByName(TunName)
	if err != nil {
		return 0, 0, false
	}
	var row windows.MibIfRow2
	row.InterfaceIndex = uint32(ifc.Index)
	if err := windows.GetIfEntry2Ex(0, &row); err != nil {
		return 0, 0, false
	}
	return row.OutOctets, row.InOctets, true
}
