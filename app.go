package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	mutexName = `Local\CapsAnswerSingleton`
	stopEvent = `Local\CapsAnswerStopEvent`
)

var (
	cfgPath string
	logPath string
	logMu   sync.Mutex
	busy    sync.Mutex
)

func logf(format string, args ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
}

func say(msg string) {
	procAttachConsole.Call(ATTACH_PARENT_PROCESS)
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		fmt.Fprintln(f, msg)
		f.Close()
	}
}

func readClipboardOnce() (string, bool, bool) {
	if r, _, _ := procOpenClipboard.Call(0); r == 0 {
		return "", false, false
	}
	defer procCloseClipboard.Call()
	if r, _, _ := procIsClipFormat.Call(CF_UNICODETEXT); r == 0 {
		return "", false, true
	}
	h, _, _ := procGetClipboardData.Call(CF_UNICODETEXT)
	if h == 0 {
		return "", false, true
	}
	sz, _, _ := procGlobalSize.Call(h)
	if sz < 2 {
		return "", false, true
	}
	const maxBytes = 1 << 20
	if sz > maxBytes {
		sz = maxBytes
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return "", false, true
	}
	defer procGlobalUnlock.Call(h)

	buf := make([]uint16, sz/2)
	procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&buf[0])), ptr, uintptr(len(buf)*2))
	return syscall.UTF16ToString(buf), true, true
}

func clipboardText() (string, bool) {
	for i := 0; i < 10; i++ {
		text, ok, opened := readClipboardOnce()
		if opened {
			return text, ok
		}
		time.Sleep(30 * time.Millisecond)
	}
	return "", false
}

func saveKey(key string) int {
	if key == "" {
		if t, ok := clipboardText(); ok {
			key = t
		}
	}
	key = strings.TrimSpace(key)
	if key == "" {
		say("no key given and the clipboard is empty")
		return 1
	}
	if strings.ContainsAny(key, " \t\r\n") {
		say("clipboard/key contains whitespace or newlines; copy only the API key and try again")
		return 1
	}

	blob, err := os.ReadFile(cfgPath)
	if err != nil {
		examplePath := filepath.Join(filepath.Dir(cfgPath), "config.example.json")
		if exBlob, exErr := os.ReadFile(examplePath); exErr == nil {
			blob = exBlob
		} else {
			say("cannot read config.json: " + err.Error())
			return 1
		}
	}
	var doc map[string]any
	if err := json.Unmarshal(blob, &doc); err != nil {
		say("config.json is not valid JSON: " + err.Error())
		return 1
	}
	doc["api_key"] = key
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		say("cannot encode config: " + err.Error())
		return 1
	}
	if err := os.WriteFile(cfgPath, out, 0o600); err != nil {
		say("cannot write config.json: " + err.Error())
		return 1
	}
	logf("api key updated")
	say("api key saved. Restart CapsAnswer for it to take effect.")
	return 0
}

func process(s *Settings) {
	defer busy.Unlock()

	jpegBytes, err := grabScreenJPEG(s.MaxWidth, s.JPEGQuality)
	if err != nil {
		logf("capture failed: %v", err)
		return
	}
	b64 := base64.StdEncoding.EncodeToString(jpegBytes)

	raw := askVision(s, b64)
	answers := parseReply(raw)
	if s.Debug {
		logf("reply=%q parsed=%v", truncate(raw, 300), answers)
	} else {
		logf("parsed=%v", answers)
	}
	if len(answers) == 0 {
		return
	}
	vk := ledVK[s.LedKey]
	for i, a := range answers {
		if i > 0 {
			time.Sleep(time.Duration(s.AnswerGapMs) * time.Millisecond)
		}
		ledPulse(vk, a, s.FlashOnMs, s.FlashOffMs)
	}
}

func runLoop(s *Settings, stopH uintptr) int {
	if r, _, err := procRegisterHotKey.Call(0, 1, uintptr(s.Mods), uintptr(s.Vk)); r == 0 {
		logf("RegisterHotKey failed for %s: %v", s.Hotkey, err)
		msg := fmt.Sprintf("Could not register %s (error %v).", s.Hotkey, err)
		procMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16Ptr(msg))),
			uintptr(unsafe.Pointer(utf16Ptr("CapsAnswer"))), MB_ICONERROR)
		return 1
	}
	defer procUnregisterHotKey.Call(0, 1)
	logf("running hotkey=%s led=%s", s.Hotkey, s.LedKey)

	var msg MSG
	handles := [1]uintptr{stopH}
	for {
		r, _, _ := procMsgWaitMulti.Call(1, uintptr(unsafe.Pointer(&handles[0])), 0, 250, QS_ALLINPUT)
		if r == WAIT_OBJECT_0 {
			logf("stop requested")
			return 0
		}
		for {
			ok, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, PM_REMOVE)
			if ok == 0 {
				break
			}
			if msg.Message == WM_QUIT {
				return 0
			}
			if msg.Message == WM_HOTKEY && msg.WParam == 1 {
				if busy.TryLock() {
					go process(s)
				} else {
					logf("press ignored, still working")
				}
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}
}

func main() {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	cfgPath = filepath.Join(dir, "config.json")
	logPath = filepath.Join(dir, "capsanswer.log")

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--help", "-h":
			say("Usage: CapsAnswer.exe [--test | --led-test [N] | --stop | --set-key [KEY] | --help]")
			os.Exit(0)
		case "--stop":
			os.Exit(stopRunning())
		case "--set-key":
			arg := ""
			if len(os.Args) > 2 {
				arg = os.Args[2]
			}
			os.Exit(saveKey(arg))
		case "--test":
			os.Exit(runTest())
		case "--led-test":
			count := 3
			if len(os.Args) > 2 {
				var n int
				if _, err := fmt.Sscanf(os.Args[2], "%d", &n); err == nil && n >= 1 && n <= 9 {
					count = n
				}
			}
			os.Exit(runLedTest(count))
		}
	}

	procSetProcessDPI.Call(^uintptr(0))
	mutexH, _, _ := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(utf16Ptr(mutexName))))
	if syscall.GetLastError() == syscall.Errno(ERROR_ALREADY_EXISTS) {
		if mutexH != 0 {
			procCloseHandle.Call(mutexH)
		}
		return
	}
	if mutexH != 0 {
		defer procCloseHandle.Call(mutexH)
	}

	s, err := loadSettings(cfgPath)
	if err != nil {
		logf("startup failed: %v", err)
		say("startup failed: " + err.Error())
		return
	}

	stopH, _, _ := procCreateEventW.Call(0, 0, 0, uintptr(unsafe.Pointer(utf16Ptr(stopEvent))))
	if stopH == 0 {
		logf("startup failed: could not create stop event")
		say("startup failed: could not create stop event")
		return
	}
	defer procCloseHandle.Call(stopH)
	os.Exit(runLoop(s, stopH))
}

func stopRunning() int {
	h, _, _ := procOpenEventW.Call(EVENT_MODIFY_STATE, 0, uintptr(unsafe.Pointer(utf16Ptr(stopEvent))))
	if h == 0 {
		say("CapsAnswer is not running")
		return 0
	}
	defer procCloseHandle.Call(h)
	procSetEvent.Call(h)
	say("stopping CapsAnswer")
	return 0
}

func runTest() int {
	s, err := loadSettings(cfgPath)
	if err != nil {
		say("config problem: " + err.Error())
		return 1
	}
	procSetProcessDPI.Call(^uintptr(0))
	say("capturing in 3 seconds... switch to the question")
	time.Sleep(3 * time.Second)

	jpegBytes, err := grabScreenJPEG(s.MaxWidth, s.JPEGQuality)
	if err != nil {
		say("capture failed: " + err.Error())
		return 1
	}
	raw := askVision(s, base64.StdEncoding.EncodeToString(jpegBytes))
	answers := parseReply(raw)
	say(fmt.Sprintf("model reply: %s", truncate(raw, 400)))
	say(fmt.Sprintf("parsed answers: %v", answers))
	if len(answers) == 0 {
		return 1
	}
	for i, a := range answers {
		if i > 0 {
			time.Sleep(time.Duration(s.AnswerGapMs) * time.Millisecond)
		}
		ledPulse(ledVK[s.LedKey], a, s.FlashOnMs, s.FlashOffMs)
	}
	return 0
}

func runLedTest(count int) int {
	s, err := loadSettings(cfgPath)
	if err != nil {
		say("config problem: " + err.Error())
		return 1
	}
	say(fmt.Sprintf("Testing LED '%s' pulsing %d times (on=%dms off=%dms)...", s.LedKey, count, s.FlashOnMs, s.FlashOffMs))
	vk := ledVK[s.LedKey]
	if vk == 0 {
		say(fmt.Sprintf("unknown led_key %q", s.LedKey))
		return 1
	}
	ledPulse(vk, count, s.FlashOnMs, s.FlashOffMs)
	say("LED test finished.")
	return 0
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
