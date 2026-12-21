# Dialtone guide

[Overview](README.md) · [Install or upgrade](START%20HERE.txt) · [Supported models](MODELS.txt) · [Build and test](#build-and-test)

Dialtone is an independent Windows controller for MiraBox Stream Dock devices. It runs locally without a cloud account, a system service or a firmware update.

## Dialtone 1.0.0 for Windows

[Download the Windows x64 ZIP](https://github.com/Mabufu/Dialtone/raw/downloads/v1.0.0/Dialtone-1.0.0-Windows-x64.zip) · [Release notes](https://github.com/Mabufu/Dialtone/releases/tag/v1.0.0) · [SHA-256 checksums](https://github.com/Mabufu/Dialtone/raw/downloads/v1.0.0/SHA256SUMS.txt)

If you already use the build with dark mode and white dock previews, you have the same executable. Your layouts and preferences carry over. For a first installation or an upgrade from an earlier build, follow the [quick start](START%20HERE.txt).

## OBS Studio beta

[Windows beta and source](https://github.com/Mabufu/Dialtone/releases/tag/v1.1.0-beta.3) · [Full setup instructions](OBS%20SETUP.txt)

**Back up `%APPDATA%\Dialtone` before testing.** Quit Dialtone first. The beta reads your existing layouts. To return to v1.0.0 after adding OBS controls, restore the backup with Dialtone closed.

1. On the same PC, open OBS Studio 28 or newer and go to **Tools → WebSocket Server Settings**. Enable the server, keep authentication enabled and click **Apply**.
2. Select **Show Connect Info**. Enter the port (usually 4455) and WebSocket password under **Actions → OBS Studio** in Dialtone. Click **Connect**.
3. Search for **OBS** in Actions. Select a key or dial gesture, choose a command, then pick a name suggested by OBS or enter it manually. Click **Apply changes**.

![Dialtone showing six OBS assignments on a white MiraBox N3](docs/obs-n3.png)

The screenshot uses a simulated N3 and OBS session. The editor shows the program scene and active streaming, recording, replay and Studio Mode indicators. Hardware keys use the artwork and titles you assign.

| Goal | Suggested assignment |
| --- | --- |
| Control a microphone | Choose **Audio input** for each dial gesture and select the same microphone three times. Left and right default to −1 and +1 dB. Press toggles mute. |
| Take a scene live | Enable **Studio Mode**, choose **Preview scene**, then **Transition to program**. **Switch scene** changes program immediately. |
| Save a highlight | Enable Replay Buffer under **Settings → Output** in OBS. Assign **Start replay buffer** and **Save replay** to separate keys. |
| Show a camera | Choose **Source visibility**, pick a scene and the camera source, then choose toggle, show or hide. |
| Control a broadcast | Use separate start and stop keys for streaming or recording. Pause and resume depend on the OBS recording encoder. |

**Test** performs the assigned command in OBS. A physical press takes effect immediately. Check assignments before going live. **Pause actions** lets you identify hardware controls without executing them.

The connection is optional and local to this computer. **Remember** encrypts the connection settings with Windows DPAPI for the current user in `%APPDATA%\Dialtone\obs.dat`. Otherwise, the password lasts only until you quit Dialtone. **Disconnect and forget** clears the saved connection. If OBS restarts, Dialtone reconnects automatically. It never retries a command after losing its reply.

## Editor appearance

Click the **moon** beside Settings to switch to dark mode, or the **sun** to return to light mode. Use the **Dock** swatches beside brightness to preview a black or white enclosure. Each of the 14 models can have its own finish in either theme.

Dialtone saves these choices immediately in `%APPDATA%\Dialtone\appearance.json`. The theme applies across models. Changing the preview leaves your key artwork, physical displays and unsaved edits untouched.

## Compatibility and verification

| MiraBox Stream Dock layout | Rotary controls | Hardware testing |
| --- | --- | --- |
| **N3** | 3 dials | **User-tested** · One physical N3 reported working. |
| N1, N4, N4 Pro, M3, K1 Pro | 1–4 dials | Simulated inputs only |
| M18, 293, 293 V2.5/V3, 293S, 293S V3, XL, Mini/Mini W, H1 Pro/Pro E | None | Simulated inputs only |

All 14 layouts have automated test coverage. Results can vary by hardware revision and firmware. See [MODELS.txt](MODELS.txt) for USB IDs and known limitations.

## Choosing a dock and starting at sign-in

The dropdown selects a model for offline editing. Connecting a recognized USB dock loads its model automatically when no edits are pending. If a draft is open, apply the draft and select the connected model. Each layout has its own profiles and revision counter. The original N3 file stays at `%APPDATA%\Dialtone\layout.json`. Other layouts use `layout-<model>.json` in the same directory. One dock can be active at a time. See [MODELS.txt](MODELS.txt) for USB IDs and revision notes.

Open Settings and enable **Start Dialtone when I sign in to Windows**. The setting defaults to off and takes effect separately from saving layouts. It adds the quoted path to the current executable with `--tray` to the current user's `Software\Microsoft\Windows\CurrentVersion\Run` key as the Dialtone value. Signing in starts the controller without launching the browser. Uncheck the setting before uninstalling or moving the executable.

## Windows volume in games

In Beta 3, **Volume up**, **Volume down** and **Mute** under **Audio & media** control the default Windows playback device through Core Audio. Existing buttons, dials and multi-actions use this automatically. Each turn changes the volume by two percentage points. Mute stays on until you toggle it. OBS audio actions still control the selected OBS input.

To test, play audio at a comfortable level, focus the game and turn the dial down several clicks. The Windows volume overlay may stay hidden. If the Windows slider changes but the game sounds the same, check the game's output in **Settings → System → Sound** and the app volume mixer. Games using a separate output or exclusive audio may respond differently.

## Automatic app icons

Quit the previous version from the system tray before starting this build. It reuses your existing layout. When the editor finds artwork for existing app assignments with the default glyph, click **Apply changes** to save it and update the dock.

1. Select an LCD key and assign **Open app or file**.
2. Browse to an executable or paste a local path. The preview shows its Windows icon. Leave the title empty to maximize the artwork or add a title beneath it.
3. Click **Apply changes**. Dialtone saves the PNG and the rotated, device-sized JPEG in the layout. The dock receives the JPEG when connected.

Changing the path updates the automatic icon. A custom icon or upload takes precedence, even if you change the path. Use **Edit icon → Use Windows icon** to switch back or refresh a cached icon after updating an app. If extraction fails, the generic symbol remains available and you can still save the action. Controls without displays and multi-action steps do not request icons.

The controller uses Windows shell APIs for the primary executable icon or associated file icon. It does not launch an app to get its icon. The editor test simulates the Windows response using the embedded Dialtone logo and checks the resulting JPEG. On Windows, `go test` also exercises native extraction from the test executable.

## Editing

- Click a key and choose an action, or drag an action onto a control. On a dial, choose the gesture first. Dropping on a different dial assigns its press. The round button icons are editor hints only.
- Click **Edit icon** to choose artwork or upload PNG, JPEG or WebP. The editor crops to a square and generates JPEGs sized for each display. Clear the title for full-bleed art. Color applies to built-in icons.
- Choose **Studio** to manage profiles. Use **+** under the dock to add a page. Assign **Go to page** to enter a page in any profile. Add a link back for folder-style navigation. Previous and Next wrap within a profile. The last page applied in the editor is the startup page.
- Choose **Hotkey** to record a chord, or use the pencil to type one like `Ctrl+Shift+S`. Supported modifiers are Ctrl, Alt, Shift and Win. Key positions use US-style names. Windows and browser shortcuts can intercept recording. The complete list of names is in actions.go.
- For apps, use Browse or paste an absolute path like `C:\Windows\System32\notepad.exe`. Use an app shortcut file for custom arguments. Browse keeps the shortcut itself. If an earlier build replaced it with the app path, choose the shortcut again. Apps start in their own folder, and shortcuts use their **Start in** folder. Websites require an HTTP or HTTPS URL. Text and hotkeys go to the foreground app. Windows can block input to elevated processes.
- Multi-actions run in order, with up to 24 steps and optional delays of 0–10,000 ms each. Use a delay after launching an app to allow it to take focus. New actions queue while a macro runs. Pause only blocks new hardware inputs, on whichever dock is connected. Quit to stop a running sequence.
- **Apply changes** validates and saves the entire layout. Closing the editor with pending edits discards them if you accept the browser warning. Hardware page changes will not replace an unsaved draft. The saved layout remains active until you apply.
- To reset, quit and move the relevant layout file to a backup location. Restart to generate the starter layout. To uninstall, disable automatic startup, quit, remove the executable and optionally delete the local layout. Never load layouts from untrusted sources. Keys can launch programs.

## Build and test

The app uses Go, Windows system DLLs and the Gorilla WebSocket library pinned in go.mod. Go downloads the dependency on the first build. The editor assets are embedded. The local HTTP server binds to 127.0.0.1 on a random port. Requests to the controller require a per-run token, the expected host and a same-origin POST. There is no cloud account or telemetry.

On 64-bit Windows with Go 1.24 or newer, run the following from the repository root in PowerShell.

```powershell
go test -buildvcs=false ./...
go build -buildvcs=false -trimpath -ldflags="-H=windowsgui" -o Dialtone.exe .
```

For a Linux cross-build and automated checks, run

```sh
go test -buildvcs=false -race ./...
GOOS=windows GOARCH=amd64 go vet -buildvcs=false ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-H=windowsgui" -o Dialtone.exe .
```

The optional Linux browser test uses Python 3 and Playwright with Chromium installed. Set the CHROMIUM environment variable to use a system copy of Chromium.

```sh
go build -buildvcs=false -o editor-check .
python3 tests/editor.py
python3 tests/models.py
python3 tests/appearance.py
go test -buildvcs=false -c -o rotary-check .
python3 tests/rotation.py
python3 tests/devices.py
# The OBS integration test also requires the Python websockets package (tested with 16.0).
python3 tests/obs.py
```

The Linux harness simulates system actions and never accesses USB. The Windows icon, version details and manifest are included for offline builds. Before each release, update the version in `tools/resources.py` and run `python3 tools/resources.py`. Builds keep their symbol information, because stripping it can contribute to antivirus false positives.

The Windows executable was cross-compiled on Linux. Automated tests cover simulated USB reports, input decoding, display packets, hot-plug selection, saved layouts, action validation, page switching and local request checks. Browser tests run in Chromium. The Linux test harness simulates the startup setting. Check sign-in, tray integration, file picking and keyboard input on your Windows PC.

The OBS test uses an authenticated local test server and simulated N3 reports. An additional Linux test with OBS Studio 30.2.3 and WebSocket 5.5.2 verified scene switching, input volume and mute, source visibility, preview, transitions, recording and replay. Streaming commands were tested in simulation. Windows password storage and physical dock operation still need a Windows test.

## References

- [OBS WebSocket protocol](https://github.com/obsproject/obs-websocket/blob/master/docs/generated/protocol.md)
- [Gorilla WebSocket](https://github.com/gorilla/websocket), see [license](WEBSOCKET-LICENSE.txt).

- [MiraBox StreamDock Device SDK](https://github.com/MiraboxSpace/StreamDock-Device-SDK), device definitions and firmware variants. See MIRABOX-LICENSE.txt.

- [Bitfocus MiraBox Stream Dock surface](https://github.com/bitfocus/companion-surface-mirabox-stream-dock), HID framing, N3 controls and device references. See BITFOCUS-LICENSE.txt.
- [Stream Dock N3 for Linux](https://github.com/asad-albadi/streamdock-n3), including its StreamDock device definitions, for input states, IDs, report dimensions and rotation. See N3-LICENSE.txt.
- Go runtime and standard library license in GO-LICENSE.txt.
