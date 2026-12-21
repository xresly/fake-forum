# fake-forum

A never-authenticating forum login wall, written in Go using only the standard library.

It serves a realistic-looking forum login / registration / password-reset flow
(multi-language, templates + static CSS) that never actually authenticates
anyone: every login attempt fails with a plausible error.

## Build & run

```sh
go build -o fakeforum .
./fakeforum
```

Templates and static assets are embedded at build time.

## One-click install (Linux + systemd)

```sh
curl -fsSL https://raw.githubusercontent.com/xresly/fake-forum/main/install.sh | sudo bash
```

The installer asks for a preset (Simplified Chinese / Traditional Chinese /
English / Japanese — each with a default site name and accent colour, both
customisable), an install directory, a listen port and a bind address, then
downloads the prebuilt binary from GitHub Releases and registers a
`fake-forum` systemd service.

Non-interactive example:

```sh
PRESET=4 INSTALL_DIR=/opt/fake-forum PORT=8081 BIND=127.0.0.1 sudo -E bash install.sh
```

## Flags

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `127.0.0.1:8081` | listen address |
| `-name` | `Members Forum` | forum display name |
| `-lang` | `ja` | `ja`, `en`, `zh` or `zh-TW` |
| `-accent` | `#b08d57` | accent colour (CSS hex) |
| `-icondir` | | directory with favicon.ico / apple-touch-icon.png / icon-512.png |
