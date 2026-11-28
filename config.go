package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
)

type Settings struct {
	Hotkey      string
	LedKey      string
	APIKey      string
	BaseURL     string
	Model       string
	Fallbacks   []string
	MaxWidth    int
	JPEGQuality int
	FlashOnMs   int
	FlashOffMs  int
	AnswerGapMs int
	ExtraInstr  string
	Debug       bool
	Mods        uint32
	Vk          uint32
}

const placeholderKey = "YOUR_API_KEY"

var ledVK = map[string]uint32{"capslock": 0x14, "scrolllock": 0x91, "numlock": 0x90}

var modMap = map[string]uint32{
	"shift": MOD_SHIFT, "alt": MOD_ALT, "ctrl": MOD_CONTROL,
	"control": MOD_CONTROL, "super": MOD_WIN, "win": MOD_WIN,
}

var keyNames = map[string]uint32{
	"space": 0x20, "enter": 0x0D, "tab": 0x09, "esc": 0x1B, "escape": 0x1B,
	"insert": 0x2D, "delete": 0x2E, "home": 0x24, "end": 0x23,
	"pageup": 0x21, "pagedown": 0x22, "left": 0x25, "up": 0x26,
	"right": 0x27, "down": 0x28,
}

func parseHotkey(spec string) (uint32, uint32, error) {
	var mods, vk uint32
	for _, part := range strings.Split(strings.ToLower(strings.ReplaceAll(spec, " ", "")), "+") {
		switch {
		case modMap[part] != 0:
			mods |= modMap[part]
		case keyNames[part] != 0:
			vk = keyNames[part]
		case len(part) == 1:
			scan, _, _ := procVkKeyScanW.Call(uintptr(rune(strings.ToUpper(part)[0])))
			if int16(scan) == -1 {
				return 0, 0, fmt.Errorf("key %q not on this layout", part)
			}
			vk = uint32(scan & 0xFF)
		default:
			return 0, 0, fmt.Errorf("unknown key part %q", part)
		}
	}
	if vk == 0 {
		return 0, 0, fmt.Errorf("hotkey has no main key")
	}
	return mods | MOD_NOREPEAT, vk, nil
}

func loadSettings(path string) (*Settings, error) {
	blob, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Hotkey      string   `json:"hotkey"`
		LedKey      string   `json:"led_key"`
		APIKey      string   `json:"api_key"`
		BaseURL     string   `json:"base_url"`
		Model       string   `json:"model"`
		Fallbacks   []string `json:"model_fallbacks"`
		MaxWidth    int      `json:"max_width"`
		JPEGQuality int      `json:"jpeg_quality"`
		FlashOnMs   int      `json:"flash_on_ms"`
		FlashOffMs  int      `json:"flash_off_ms"`
		AnswerGapMs int      `json:"answer_gap_ms"`
		ExtraInstr  string   `json:"extra_instruction"`
		Debug       bool     `json:"debug"`
	}
	if err := json.Unmarshal(blob, &raw); err != nil {
		return nil, err
	}

	s := &Settings{
		Hotkey:      raw.Hotkey,
		LedKey:      strings.ToLower(strings.TrimSpace(raw.LedKey)),
		APIKey:      strings.TrimSpace(raw.APIKey),
		BaseURL:     strings.TrimRight(raw.BaseURL, "/"),
		Model:       raw.Model,
		Fallbacks:   raw.Fallbacks,
		MaxWidth:    orInt(raw.MaxWidth, 1600),
		JPEGQuality: clampInt(orInt(raw.JPEGQuality, 80), 1, 100),
		FlashOnMs:   orInt(raw.FlashOnMs, 180),
		FlashOffMs:  orInt(raw.FlashOffMs, 220),
		AnswerGapMs: orInt(raw.AnswerGapMs, 1100),
		ExtraInstr:  raw.ExtraInstr,
		Debug:       raw.Debug,
	}
	if s.APIKey == "" {
		s.APIKey = strings.TrimSpace(os.Getenv("CAPSANSWER_API_KEY"))
	}
	if s.APIKey == "" || s.APIKey == placeholderKey {
		return nil, fmt.Errorf("no api_key: set CAPSANSWER_API_KEY, run --set-key, or set it in config.json")
	}
	if s.BaseURL == "" || s.Model == "" {
		return nil, fmt.Errorf("base_url and model are required")
	}
	if err := validateBaseURL(s.BaseURL); err != nil {
		return nil, err
	}
	if _, ok := ledVK[s.LedKey]; !ok {
		s.LedKey = ""
	}
	if s.Hotkey == "" {
		s.Hotkey = "shift+alt+c"
	}
	mods, vk, err := parseHotkey(s.Hotkey)
	if err != nil {
		return nil, err
	}
	s.Mods, s.Vk = mods, vk
	return s, nil
}

func orInt(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func validateBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid base_url: %w", err)
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		if u.Host == "" {
			return fmt.Errorf("base_url must include a host")
		}
		return nil
	case "http":
		host := strings.ToLower(u.Hostname())
		if host == "localhost" || host == "127.0.0.1" || host == "::1" {
			return nil
		}
		return fmt.Errorf("insecure base_url scheme %q: use https:// (http:// is allowed only for localhost)", u.Scheme)
	default:
		return fmt.Errorf("unsupported base_url scheme %q: use https://", u.Scheme)
	}
}
