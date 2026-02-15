package notification

import (
	"golang.org/x/sys/windows"
)

var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	procMessageBeep = user32.NewProc("MessageBeep")
)

const mbIconExclamation = 0x00000030

// PlayAlertSound plays the Windows system exclamation sound.
func PlayAlertSound() {
	procMessageBeep.Call(uintptr(mbIconExclamation))
}
