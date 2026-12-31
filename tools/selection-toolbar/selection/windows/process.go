//go:build windows

package windows

import (
	"os"
	"sort"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ProcessInfo is a running process executable name with its extracted icon PNG.
type ProcessInfo struct {
	Name string
	Icon []byte
}

// WindowProcessName returns the lower-case executable name of a window's process.
func WindowProcessName(target uintptr) string {
	if target == 0 {
		return ""
	}
	var pid uint32
	windows.GetWindowThreadProcessId(windows.HWND(target), &pid)
	return processBaseName(processImagePath(pid))
}

func processImagePath(pid uint32) string {
	if pid == 0 {
		return ""
	}
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(handle)
	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(handle, 0, &buf[0], &size); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}

func processBaseName(path string) string {
	name := strings.TrimSpace(path)
	if idx := strings.LastIndexAny(name, `\/`); idx >= 0 {
		name = name[idx+1:]
	}
	return strings.ToLower(strings.TrimSpace(name))
}

// ListRunningProcesses returns sorted unique running processes with cached icons.
func ListRunningProcesses() []ProcessInfo {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snapshot)
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	if err := windows.Process32First(snapshot, &entry); err != nil {
		return nil
	}
	var rawNames []string
	byName := map[string][]uint32{}
	for {
		name := processBaseName(windows.UTF16ToString(entry.ExeFile[:]))
		rawNames = append(rawNames, name)
		if name != "" {
			byName[name] = append(byName[name], entry.ProcessID)
		}
		if err := windows.Process32Next(snapshot, &entry); err != nil {
			break
		}
	}
	own := ""
	if exe, err := os.Executable(); err == nil {
		own = processBaseName(exe)
	}
	names := normalizeProcessNames(rawNames, own)
	out := make([]ProcessInfo, 0, len(names))
	for _, name := range names {
		var icon []byte
		for _, pid := range byName[name] {
			path := processImagePath(pid)
			if path == "" {
				continue
			}
			if icon = processIcon(path); len(icon) > 0 {
				break
			}
		}
		out = append(out, ProcessInfo{Name: name, Icon: icon})
	}
	return out
}

func normalizeProcessNames(names []string, exclude string) []string {
	exclude = strings.ToLower(strings.TrimSpace(exclude))
	seen := make(map[string]bool, len(names))
	out := make([]string, 0, len(names))
	for _, raw := range names {
		name := processBaseName(raw)
		if name == "" || name == exclude || !strings.HasSuffix(name, ".exe") || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
