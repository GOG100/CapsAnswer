# Security Policy

## Supported Versions

Only the latest release / `main` branch of CapsAnswer is actively supported with security updates.

## Reporting a Vulnerability

Please **do not** report security vulnerabilities through public GitHub issues.

Instead, please use GitHub's **Private Vulnerability Reporting** ("Security" tab → "Advisories" → "Report a vulnerability") to submit details privately.

When reporting, please include:
- A description of the issue and potential impact
- Steps to reproduce or a proof-of-concept
- Any suggested mitigations

## Security & Privacy Model

- **API Keys**: Prefer the `CAPSANSWER_API_KEY` environment variable over storing keys in `config.json`. Never commit `config.json` to version control.
- **Transport Security**: Remote `base_url` endpoints must use `https://`. Plain `http://` is restricted to loopback addresses (`localhost`, `127.0.0.1`, `[::1]`).
- **Screen Capture Scope**: Triggering the hotkey captures the entire Windows virtual desktop across all monitors and sends the encoded JPEG to the configured `base_url`.
- **Logging**: By default (`"debug": false`), raw model responses and HTTP error bodies are not written to `capsanswer.log`.

## Code Signing Policy

Free code signing is provided by [SignPath.io](https://signpath.io/), using a certificate by [SignPath Foundation](https://signpath.org/).

- **Signers & Approvers**: Release binaries are built and submitted exclusively from the automated [Release workflow](.github/workflows/release.yml) on `main`, with signing requests and repository changes reviewed/approved by the project maintainers.
- **Privacy Policy**: CapsAnswer does not collect or transmit telemetry; screenshots are sent only to the user-configured `base_url` when the hotkey is triggered.
