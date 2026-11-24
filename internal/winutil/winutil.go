// Package winutil holds small Windows helpers: process listing, autostart via
// Task Scheduler, single instance, and memory trimming.
package winutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type Proc struct {
	Exe  string // chrome.exe
	Path string // full path
}

// RunningApps lists distinct user-visible executables (deduped by path).
func RunningApps() []Proc {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	self, _ := os.Executable()
	winDir := strings.ToLower(os.Getenv("SystemRoot"))
	seen := map[string]bool{}
	var out []Proc
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		path := imagePath(e.ProcessID)
		if path == "" || strings.EqualFold(path, self) {
			continue
		}
		low := strings.ToLower(path)
		// hide Windows' own system processes; they are noise in the picker
		if winDir != "" && strings.HasPrefix(low, winDir+`\system32\`) {
			continue
		}
		if seen[low] {
			continue
		}
		seen[low] = true
		out = append(out, Proc{Exe: filepath.Base(path), Path: path})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Exe) < strings.ToLower(out[j].Exe) })
	return out
}

func imagePath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

const taskName = "LiteRay"

func hidden(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return cmd
}

// SetAutostart creates or removes a logon task that runs elevated, so the
// app starts at login without a UAC prompt.
func SetAutostart(on bool) error {
	if !on {
		out, err := hidden(exec.Command("schtasks", "/Delete", "/TN", taskName, "/F")).CombinedOutput()
		if err != nil && !strings.Contains(strings.ToLower(string(out)), "cannot find") {
			return &cmdError{string(out)}
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	tr := `"` + exe + `" --autostart`
	out, err := hidden(exec.Command("schtasks", "/Create", "/TN", taskName, "/TR", tr,
		"/SC", "ONLOGON", "/RL", "HIGHEST", "/F")).CombinedOutput()
	if err != nil {
		return &cmdError{string(out)}
	}
	return nil
}

type cmdError struct{ out string }

func (e *cmdError) Error() string { return strings.TrimSpace(e.out) }

// SingleInstance returns false if another LiteRay is already running.
func SingleInstance() bool {
	name, _ := windows.UTF16PtrFromString(`Local\LiteRay.SingleInstance`)
	_, err := windows.CreateMutex(nil, true, name)
	return err != windows.ERROR_ALREADY_EXISTS
}

// WaitQuitSignal blocks until the named event Local\LiteRay.Quit is set.
// LiteRay runs elevated, so the event gets a DACL and medium integrity label
// that let a normal (non-admin) process ask it to quit:
//
//	[Threading.EventWaitHandle]::OpenExisting('Local\LiteRay.Quit').Set()
//
// Returns false (and never fires) if the event can't be set up.
func WaitQuitSignal() bool {
	sd, err := windows.SecurityDescriptorFromString("D:(A;;GA;;;WD)S:(ML;;NW;;;ME)")
	if err != nil {
		return false
	}
	sa := &windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	name, _ := windows.UTF16PtrFromString(`Local\LiteRay.Quit`)
	// Auto-reset event. Another process may still hold a handle from an
	// earlier run (with a stale signal), so accept ALREADY_EXISTS and clear it.
	h, err := windows.CreateEvent(sa, 0, 0, name)
	if h == 0 || (err != nil && err != windows.ERROR_ALREADY_EXISTS) {
		return false
	}
	windows.ResetEvent(h)
	ev, err := windows.WaitForSingleObject(h, windows.INFINITE)
	return err == nil && ev == windows.WAIT_OBJECT_0
}

// Terminate ends the process immediately without running DLL detach code.
func Terminate() {
	windows.TerminateProcess(windows.CurrentProcess(), 0)
	os.Exit(0)
}

// TrimMemory returns freed Go heap to the OS and trims the working set.
// Called when the window is hidden to the tray.
func TrimMemory() {
	debug.FreeOSMemory()
	windows.SetProcessWorkingSetSizeEx(windows.CurrentProcess(), ^uintptr(0), ^uintptr(0), 0)
}
