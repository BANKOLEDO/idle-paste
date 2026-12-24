# Idle Paste

Idle Paste is a small pastebin with idle expiry. Its clock resets when a paste
is read; burn-after-one-read pastes are removed as soon as they are opened.
Expired and burned links leave a short-lived tombstone that says what happened.

## Run

```powershell
go run .
```

Open [http://localhost:8080](http://localhost:8080). The server uses
`idle-paste.db` in the current directory; set `IDLE_PASTE_DB` to change it and
`PORT` to change the default port `8080`.

## Develop (auto-restart)

```powershell
.\dev.bat
```

Double-click `dev.bat` instead if PowerShell blocks `dev.ps1` (execution policy).

Rebuilds and restarts on every edit (via [Air](https://github.com/air-verse/air); installs itself the first time). `go run .` compiles a fresh temp exe each run, which makes Windows Firewall prompt every time — avoid it for dev. Instead, once, run `.\dev-firewall.ps1` in PowerShell as Administrator to allow this project's `idle-paste.exe`; Air rebuilds that same path, so the prompt never repeats.

Build a self-contained executable with `go build -o idle-paste.exe .`. Reads
reset the selected idle window; an open, visible paste page refreshes it while
you read. Burn-after-one-read pastes are removed when opened. Expired and
burned tombstones are kept for 30 days. Put the server behind HTTPS before
exposing it to the public internet.

## Assets

The state illustrations in `web/assets/doodles/` are Open Peeps characters by
Pablo Stanley (CC0 1.0), generated with DiceBear. The Inter typeface in
`web/assets/inter.woff2` is by Rasmus Andersson under the SIL Open Font License
1.1. The site icon in `web/assets/icon.svg` is original to this project.
