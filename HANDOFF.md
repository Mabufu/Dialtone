# Dialtone developer handoff

Dialtone is a Windows 10/11 x64 tray app for one wired MiraBox Stream Dock. The Go executable serves an embedded browser editor and runs saved actions even with the editor closed.

| Baseline | What to know |
| --- | --- |
| [Stable v1.0.0](https://github.com/Mabufu/Dialtone/releases/tag/v1.0.0) | Default download. Cannot read layouts containing OBS actions. |
| [Prerelease v1.1.0-beta.3](https://github.com/Mabufu/Dialtone/releases/tag/v1.1.0-beta.3) · [source at e196b57](https://github.com/Mabufu/Dialtone/commit/e196b57fd6a884f4ed6b945d1fcb0e99da3bee3f) | Includes 27 OBS commands, stationary dial markers and direct Windows volume control. |

## Next check — Windows volume in Final Fantasy XI

A user reported that volume worked after Alt+Tab but stopped while the game had focus. Earlier builds sent simulated media keys. Beta 3 uses Core Audio to adjust the default playback device directly. **The in-game result remains unconfirmed.**

1. Quit Dialtone from the tray and back up `%APPDATA%\Dialtone`. Exit the vendor controller. Run Beta 3 as a normal user with the N3 connected.
2. Check the dial's **Audio & media** assignments for **Volume down**, **Volume up** and **Mute**. Existing mappings should work unchanged. Start at a comfortable volume on the Windows default output.
3. Establish a desktop baseline. With the game focused, turn down five clicks, turn up five and press twice. Expect about ten percentage points down and back, then mute and unmute. Turning while muted should preserve mute. The Windows overlay may stay hidden.
4. Repeat with the editor closed and after switching the default output to a headset. Record the Windows version, dock revision, game display mode, output device and observed levels.

If the slider moves but game audio stays unchanged, check the game's output routing and exclusive audio mode. If the slider stays still, use **Pause actions** to check that the editor sees the dial. Resume actions and capture any Windows audio error code. [Troubleshooting](GUIDE.md#windows-volume-in-games)

## What has been tested

- **Hardware** — A user reported an earlier build working on one physical N3. The other 13 [layouts](MODELS.txt) have simulation coverage only. Check the USB ID, report size and firmware revision when investigating a mismatch.
- **OBS** — A user confirmed connection on Windows. Selected commands were tested with OBS Studio 30.2.3 on Linux. Automated tests use a simulated N3 and an authenticated test server. Verify actions on Windows in an offline scene collection, including reconnect and remembered credentials. Streaming commands have simulation coverage only. **Test** executes real actions. [OBS setup](OBS%20SETUP.txt)
- **Windows volume** — Tests cover limits, mute, errors and simulated COM calls. Wine received the expected arguments but its test driver lacked the master-volume setter. A real Windows playback device is still needed.

## Where to make changes

| Area | Entry points and behaviour |
| --- | --- |
| App lifecycle | [main.go](main.go) starts the loopback server, dock watcher, action worker and OBS monitor. [platform_windows.go](platform_windows.go) owns the tray and Windows actions. [startup_windows.go](startup_windows.go) handles opt-in sign-in with `--tray`. |
| Dock I/O | [hid_windows.go](hid_windows.go) opens the HID interface. [dock.go](dock.go) manages sessions, display updates and reconnects. [models.go](models.go) maps reports to controls and defines LCD dimensions. |
| Actions | [actions.go](actions.go) validates layouts and dispatches actions. One shared worker runs queued steps in order. [input.go](input.go) keeps recent control indices for editor feedback. Pausing blocks new hardware actions while existing sequences finish. |
| Audio | [volume.go](volume.go) applies two percentage points per step. [volume_windows.go](volume_windows.go) resolves the default output on each action. OBS input levels use a separate path and dB units. |
| OBS | [obs.go](obs.go) manages connection state, [obs_wire.go](obs_wire.go) handles WebSocket requests and [obs_actions.go](obs_actions.go) validates and runs commands. Keep [ui/obs.js](ui/obs.js) aligned with the Go command names. |
| Editor | [ui/app.js](ui/app.js) handles layouts, assignments and artwork. [ui/style.css](ui/style.css) styles the editor and dock finishes. Keep dial markers stationary with a brief highlight on input. This was an intentional change in Beta 2. |

## Data and compatibility

All versions share `%APPDATA%\Dialtone`, even when extracted to separate folders. The N3 uses `layout.json`, other models use `layout-<model>.json`, and `appearance.json` holds the global theme and per-model finishes. Keep saved action names compatible. Layouts are plain JSON and may launch programs.

The editor uses a random loopback port, per-run token and host and origin checks. OBS connects locally, normally on port 4455. Optional saved credentials use Windows DPAPI in `obs.dat`. Keep editor URLs, user layouts and credentials out of public issues and release archives.

**Rollback to v1.0.0** — Quit the beta and restore the full pre-beta backup before launching stable if you saved OBS actions. Check the sign-in entry if you moved the executable.

## Build, test and publish

Use Go 1.24 or newer. From the repository root on Windows x64, run the following in PowerShell.

```powershell
go test -buildvcs=false ./...
go vet -buildvcs=false ./...
go build -buildvcs=false -trimpath -ldflags="-H=windowsgui" -o Dialtone.exe .
```

The build embeds `ui/`. Rebuild after editor changes. The [build guide](GUIDE.md#build-and-test) includes Linux cross-compilation, race checks and Playwright commands. The Linux harness simulates USB and Windows actions. Run [rotary feedback](tests/rotation.py) and [OBS integration](tests/obs.py) checks after changing input handling.

1. Set the version in [tools/resources.py](tools/resources.py) and run it. Update the relevant version links in [README](README.md), [GUIDE](GUIDE.md), [START HERE](START%20HERE.txt) and [OBS SETUP](OBS%20SETUP.txt). Test and commit the source on `main`.
2. Export the source ZIP from that commit with `git archive`. Build from the exported source. Package `Dialtone.exe` and the root `*.txt` files, including third-party notices, in the Windows ZIP.
3. Add both ZIPs and `SHA256SUMS.txt` to a new version directory on the [downloads branch](https://github.com/Mabufu/Dialtone/tree/downloads/v1.1.0-beta.3). Download the public files and verify both hashes.
4. Tag the tested source commit on `main`. Link the versioned files in the GitHub release notes. Keep experimental builds marked as prereleases and document outstanding hardware checks. The published Windows builds are unsigned.
