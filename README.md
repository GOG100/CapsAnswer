# CapsAnswer

CapsAnswer is a lightweight, zero-dependency Go utility for Windows that captures the screen on a global hotkey, queries an OpenAI-compatible vision model for multiple-choice question answers, and answers by blinking a keyboard LED (`Caps Lock`, `Scroll Lock`, or `Num Lock`).

---

## Table of Contents

- [How It Works](#how-it-works)
- [Privacy & Security](#privacy--security)
- [Installation (Windows)](#installation-windows)
- [Configuration](#configuration)
- [CLI Usage](#cli-usage)
- [Troubleshooting](#troubleshooting)
- [License](#license)

---

## How It Works

1. Registers a global hotkey (default: `Shift+Alt+C`).
2. Captures the Windows virtual desktop (`GDI BitBlt`), optionally downscales to `max_width`, and encodes as JPEG.
3. Sends the image to an OpenAI-compatible `/chat/completions` endpoint (default: Gemini OpenAI-compatible endpoint).
4. Parses the JSON answer indices (`1..9`) and pulses the configured keyboard LED (`capslock`, `scrolllock`, or `numlock`), then restores the LED's original state.

---

## Privacy & Security

Read this carefully before using CapsAnswer:

- **Full Virtual-Desktop Capture**: Pressing the hotkey captures **all connected monitors** (the entire virtual screen), not only the active window. Anything visible on screen—messages, emails, passwords, notifications, or sensitive documents—will be included in the JPEG sent to your configured `base_url`.
- **External API Transmission**: Screenshots are sent to the third-party provider configured in `base_url` and are subject to that provider's data handling and retention policies. Use a local model endpoint (`http://localhost:...`) if you do not want screenshots leaving your machine.
- **HTTPS Enforcement**: Non-local `base_url` values must use `https://`. Plain `http://` is permitted only for `localhost`, `127.0.0.1`, and `[::1]`.
- **API Key Handling**:
  - Prefer setting the `CAPSANSWER_API_KEY` environment variable rather than storing your key in `config.json`.
  - If you use `config.json`, keep it out of version control (it is listed in `.gitignore`) and avoid placing the app in a shared directory, as Windows file permissions are inherited from the folder.
- **Local Logging (`capsanswer.log`)**: By default (`"debug": false`), CapsAnswer logs only startup/shutdown events, HTTP status codes, and parsed answer numbers. Raw model replies and HTTP error bodies are logged only when `"debug": true` is enabled.
- **Windows Defender / SmartScreen**: Official release binaries are intended to be Authenticode-signed via [SignPath.io](https://signpath.io/) (see the Code Signing Policy in [SECURITY.md](SECURITY.md)). Always verify `CapsAnswer.exe.sha256` (`Get-FileHash .\CapsAnswer.exe -Algorithm SHA256` in PowerShell). If you download an unsigned build or see a SmartScreen prompt, you can build from source or run `Unblock-File .\CapsAnswer.exe` after verifying the checksum.
- **Responsible Use**: Use CapsAnswer only in authorized environments and in compliance with applicable terms of service, institutional policies, and local laws.

---

## Installation (Windows)

### Prerequisites

- Windows 10 or Windows 11
- [Go 1.21+](https://go.dev/dl/)
- An API key for an OpenAI-compatible vision model
- Keyboard with Caps Lock / Num Lock / Scroll Lock LED

### Steps

1. **Clone the repository**:

   ```cmd
   git clone https://github.com/<your-username>/CapsAnswer.git
   cd CapsAnswer
   ```

2. **Build `CapsAnswer.exe`**:

   ```cmd
   build.bat
   ```

   Or manually:

   ```cmd
   go build -trimpath -ldflags "-H windowsgui -s -w" -o CapsAnswer.exe .
   ```

3. **Configure your API key** (choose one method):
   - **Recommended (environment variable)**:
     ```cmd
     setx CAPSANSWER_API_KEY "your-api-key-here"
     ```
     Open a new terminal window after running `setx`.
   - **Or store in `config.json` via clipboard**:
     Copy your API key (single line, no spaces) and run:
     ```cmd
     set_key.bat
     ```
     _(This creates `config.json` from `config.example.json` if needed and writes `api_key`.)_

4. **Test**:

   ```cmd
   CapsAnswer.exe --test
   ```

   Switch to a window displaying a multiple-choice question within 3 seconds and confirm the LED blinks.

5. **Run & optionally enable sign-in startup**:

   ```cmd
   install_capsanswer_windows.bat
   ```

6. **Stop or Uninstall**:
   - Stop the running background process: `stop_capsanswer_windows.bat`
   - Stop and remove the Windows sign-in startup entry: `uninstall_capsanswer_windows.bat`

---

## Configuration

Copy `config.example.json` to `config.json` and adjust as needed:

| Key                 | Default                                                      | Description                                                       |
| ------------------- | ------------------------------------------------------------ | ----------------------------------------------------------------- |
| `hotkey`            | `"shift+alt+c"`                                              | Global hotkey (`shift`, `alt`, `ctrl`, `win` + key)               |
| `led_key`           | `"capslock"`                                                 | LED to blink: `capslock`, `scrolllock`, or `numlock`              |
| `api_key`           | `""`                                                         | API key (leave empty to use `CAPSANSWER_API_KEY` env var)         |
| `base_url`          | `"https://generativelanguage.googleapis.com/v1beta/openai/"` | OpenAI-compatible base URL (`https://` required for remote hosts) |
| `model`             | `"gemini-3.5-flash-lite"`                                    | Primary vision model                                              |
| `model_fallbacks`   | `["gemini-3.5-flash"]`                                       | Fallback models tried on failure                                  |
| `max_width`         | `1600`                                                       | Downscale screenshot width in pixels before upload                |
| `jpeg_quality`      | `80`                                                         | JPEG quality (`1`–`100`)                                          |
| `flash_on_ms`       | `400`                                                        | LED on duration per blink (ms)                                    |
| `flash_off_ms`      | `450`                                                        | Gap between blinks in the same answer (ms)                        |
| `answer_gap_ms`     | `1300`                                                       | Pause between multiple answers (ms)                               |
| `extra_instruction` | `""`                                                         | Optional extra instruction appended to the vision prompt          |
| `debug`             | `false`                                                      | Log raw model replies and HTTP error bodies to `capsanswer.log`   |

---

## CLI Usage

```cmd
CapsAnswer.exe              # Start background listener
CapsAnswer.exe --test       # Capture after 3s delay, print reply, blink LED
CapsAnswer.exe --led-test 4 # Test LED blinking directly (e.g. 4 pulses) without screenshot/API
CapsAnswer.exe --set-key    # Save API key from clipboard (or pass key as arg)
CapsAnswer.exe --stop       # Signal running instance to exit
CapsAnswer.exe --help       # Show usage
```

---

## Troubleshooting

- **`Could not register shift+alt+c`**: Another application already owns that global hotkey. Change `"hotkey"` in `config.json` and restart.
- **No LED blinks**: Verify `--test` output and check `capsanswer.log`. Some laptops/keyboards without physical LEDs (or virtualized environments) do not reflect synthetic lock-key toggles.
- **API errors**: Ensure `CAPSANSWER_API_KEY` or `config.json` `api_key` is valid and `base_url` / `model` match your provider.

---

## License

MIT — see [LICENSE](LICENSE).
