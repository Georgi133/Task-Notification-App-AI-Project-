package singleinstance

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const mutexName = "Global\\TaskNotifier_SingleInstance"

// Lock acquires a system-wide named mutex. If another instance already
// holds it, that instance is terminated first so the new one takes over.
// Returns a release function that must be called on exit.
func Lock() (release func(), err error) {
	name, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, fmt.Errorf("utf16 conversion: %w", err)
	}

	handle, err := windows.CreateMutex(nil, false, name)
	if err == nil {
		// No other instance — we got the mutex immediately.
		return closerFunc(handle), nil
	}

	// Another instance holds the mutex. Kill it and retry.
	killOtherInstances()
	time.Sleep(500 * time.Millisecond)

	handle, err = windows.CreateMutex(nil, false, name)
	if err != nil {
		return nil, fmt.Errorf("could not acquire mutex after killing old instance: %w", err)
	}
	return closerFunc(handle), nil
}

func closerFunc(handle windows.Handle) func() {
	return func() {
		windows.ReleaseMutex(handle)
		windows.CloseHandle(handle)
	}
}

// killOtherInstances terminates all other processes with the same executable name.
func killOtherInstances() {
	self := uint32(os.Getpid())
	exeName := strings.ToLower(filepath.Base(os.Args[0]))

	// Ensure the name ends with .exe for comparison.
	if !strings.HasSuffix(exeName, ".exe") {
		exeName += ".exe"
	}

	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return
	}
	defer windows.CloseHandle(snap)

	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))

	if err := windows.Process32First(snap, &pe); err != nil {
		return
	}

	for {
		name := strings.ToLower(windows.UTF16ToString(pe.ExeFile[:]))
		if name == exeName && pe.ProcessID != self {
			if h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pe.ProcessID); err == nil {
				windows.TerminateProcess(h, 0)
				windows.CloseHandle(h)
			}
		}
		if err := windows.Process32Next(snap, &pe); err != nil {
			break
		}
	}
}
