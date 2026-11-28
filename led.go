package main

import (
	"time"
	"unsafe"
)

func sendKey(vk uint32, up bool) {
	var flags uint32
	if up {
		flags |= KEYEVENTF_KEYUP
	}
	if vk == 0x90 {
		flags |= KEYEVENTF_EXTENDEDKEY
	}
	scan, _, _ := procMapVirtualKeyW.Call(uintptr(vk), 0)
	in := INPUT{
		Type: INPUT_KEYBOARD,
		Ki: KEYBDINPUT{
			Vk:    uint16(vk),
			Scan:  uint16(scan),
			Flags: flags,
		},
	}
	if r, _, _ := procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in)); r != 1 {
		logf("SendInput failed vk=0x%02X", vk)
	}
}

// tapKey presses and releases a key with a small hold duration to ensure
// wireless transceiver/firmware captures the key event reliably.
func tapKey(vk uint32) {
	sendKey(vk, false)
	time.Sleep(20 * time.Millisecond)
	sendKey(vk, true)
}

// ledToggled reports the lock key's toggle bit (low bit of GetKeyState).
// GetAsyncKeyState's low bit means "pressed since last call", not "on", so it
// must not be used here.
func ledToggled(vk uint32) bool {
	r, _, _ := procGetKeyState.Call(uintptr(vk))
	return r&1 != 0
}

// ledPulse blinks the LED count times and leaves it as it found it.
// The toggle state is read once, up front; every tap is paired, so a stale
// read only inverts the blinks and never leaves the key flipped.
func ledPulse(vk uint32, count, onMs, offMs int) {
	if vk == 0 {
		return
	}
	count = clampInt(count, 1, 9)
	startOn := ledToggled(vk)
	if startOn {
		tapKey(vk) // off, so the blinks read as on-flashes
		time.Sleep(time.Duration(offMs) * time.Millisecond)
	}
	for i := 0; i < count; i++ {
		tapKey(vk) // on
		time.Sleep(time.Duration(onMs) * time.Millisecond)
		tapKey(vk) // off
		if i < count-1 {
			time.Sleep(time.Duration(offMs) * time.Millisecond)
		}
	}
	if startOn {
		time.Sleep(time.Duration(offMs) * time.Millisecond)
		tapKey(vk) // back on
	}
}
