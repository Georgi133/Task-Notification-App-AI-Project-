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

var (
	kernel32           = windows.NewLazySystemDLL("kernel32.dll")
	procCreateMutexW   = kernel32.NewProc("CreateMutexW")
)

const errorAlreadyExists = 183 // ERROR_ALREADY_EXISTS

// Lock acquires a system-wide named mutex. If another instance already
// holds it, that instance is terminated first so the new one takes over.
// Returns a release function that must be called on exit.
func Lock() (release func(), err error) {
	namePtr, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, fmt.Errorf("utf16 conversion: %w", err)
	}

	// Call CreateMutexW directly so we can inspect the last error code.
	// Go's windows.CreateMutex wrapper discards ERROR_ALREADY_EXISTS
	// because the handle is valid in that case.
	handle, _, lastErr := procCreateMutexW.Call(
		0,                              // lpMutexAttributes
		0,                              // bInitialOwner = false
		uintptr(unsafe.Pointer(namePtr)),
	)

	if handle == 0 {
		return nil, fmt.Errorf("CreateMutex failed: %v", lastErr)
	}

	if lastErr.(windows.Errno) == errorAlreadyExists {
		// Another instance is running. Close our duplicate handle,
		// kill the old process, wait for it to exit, then create fresh.
		windows.CloseHandle(windows.Handle(handle))

		killOtherInstances()
		time.Sleep(500 * time.Millisecond)

		handle, _, lastErr = procCreateMutexW.Call(
			0, 0, uintptr(unsafe.Pointer(namePtr)),
		)
		if handle == 0 {
			return nil, fmt.Errorf("CreateMutex failed after kill: %v", lastErr)
		}
	}

	h := windows.Handle(handle)
	return func() {
		windows.ReleaseMutex(h)
		windows.CloseHandle(h)
	}, nil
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
