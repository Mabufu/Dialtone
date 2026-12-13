# Dialtone

A local Windows x64 controller and visual editor for MiraBox Stream Dock devices. Read [START HERE.txt](START%20HERE.txt) before connecting the device. This is independent software with an experimental USB driver. It does not install a service or flash firmware.

**[Download Dialtone for Windows 10/11 x64](https://github.com/Mabufu/Dialtone/raw/693839621772a92c6f9da08a4a1d0860b87c3aec/Dialtone-Rotary-Windows-x64.zip)** · [N3 preview](https://github.com/Mabufu/Dialtone/raw/693839621772a92c6f9da08a4a1d0860b87c3aec/Dialtone-Rotary-Preview.mp4) · [Source ZIP](https://github.com/Mabufu/Dialtone/raw/693839621772a92c6f9da08a4a1d0860b87c3aec/Dialtone-Rotary-Source.zip) · [Checksums](https://github.com/Mabufu/Dialtone/raw/693839621772a92c6f9da08a4a1d0860b87c3aec/SHA256SUMS.txt)

This is an unsigned prerelease tested with simulated USB inputs. Extract the Windows ZIP before launching `Dialtone.exe`.

## Choosing a dock and starting at sign-in

The dropdown selects a model for offline editing. Connecting a recognized USB dock loads its model automatically when no edits are pending. If a draft is open, apply the draft and select the connected model. Each layout has its own profiles and revision counter. The original N3 file stays at `%APPDATA%\Dialtone\layout.json`. Other layouts use `layout-<model>.json` in the same directory. One dock can be active at a time. See [MODELS.txt](MODELS.txt) for USB IDs and revision notes.

Open Settings and enable **Start Dialtone when I sign in to Windows**. The setting defaults to off and takes effect separately from saving layouts. It adds the quoted path to the current executable with `--tray` to the current user's `Software\Microsoft\Windows\CurrentVersion\Run` key as the Dialtone value. Signing in starts the controller without launching the browser. Uncheck the setting before uninstalling or moving the executable.

## Rotary feedback

Open the editor and turn a dial on an N1, N3, N4, N4 Pro, M3 or K1 Pro. Each marker moves independently by 15° per reported step. The angle shows relative movement and can continue past a volume limit. A press briefly highlights the dial. **Pause actions** lets you check the controls without triggering their assignments. The editor skips interpolation when the browser requests reduced motion.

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
- For apps, use Browse or paste an absolute path like `C:\Windows\System32\notepad.exe`. Use an app shortcut file for custom arguments. Websites require an HTTP or HTTPS URL. Text and hotkeys go to the foreground app. Windows can block input to elevated processes.
- Multi-actions run in order, with up to 24 steps and optional delays of 0–10,000 ms each. Use a delay after launching an app to allow it to take focus. New actions queue while a macro runs. Pause only blocks new hardware inputs. Quit to stop a running sequence.
- **Apply changes** validates and saves the entire layout. Closing the editor with pending edits discards them if you accept the browser warning. Hardware page changes will not replace an unsaved draft. The saved layout remains active until you apply.
- To reset, quit and move the relevant layout file to a backup location. Restart to generate the starter layout. To uninstall, disable automatic startup, quit, remove the executable and optionally delete the local layout. Never load layouts from untrusted sources. Keys can launch programs.

## Build and test

The app uses only the Go standard library and Windows system DLLs. The editor assets are embedded. The local HTTP server binds to 127.0.0.1 on a random port. Requests to the controller require a per-run token, the expected host and a same-origin POST. There is no cloud account or telemetry.

On 64-bit Windows with Go 1.24 or newer, run the following from this folder in PowerShell.

```powershell
go test -buildvcs=false ./...
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o Dialtone.exe .
```

For a Linux cross-build and automated checks, run

```sh
go test -buildvcs=false -race ./...
GOOS=windows GOARCH=amd64 go vet -buildvcs=false ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o Dialtone.exe .
```

The optional Linux browser test uses Python 3 and Playwright with Chromium installed. Set the CHROMIUM environment variable to use a system copy of Chromium.

```sh
go build -buildvcs=false -o editor-check .
python3 tests/editor.py
python3 tests/models.py
go test -buildvcs=false -c -o rotary-check .
python3 tests/rotation.py
```

The Linux harness simulates system actions and never accesses USB. The Windows icon resource is included for offline builds. Regenerate with `go run github.com/akavel/rsrc@v0.10.2 -ico dialtone.ico -arch amd64` if needed.

## Compatibility and verification

Fourteen layouts cover the models listed in the MiraBox Python Device SDK at the time of this build. The controller uses its own HID implementation. The tests simulate known input codes, image slots, report lengths and hot-plug selection. Real USB compatibility depends on the hardware and firmware. See MODELS.txt for known limitations.

The executable was cross-compiled on Linux. Simulated tests cover input decoding, display packet framing, config persistence, action validation, page switching and local request checks. The browser workflow was exercised in Chromium. The login setting uses an in-memory stand-in in the Linux test harness. Physical USB behavior, Windows login and tray integration, file picking and input injection still require a Windows PC and the actual dock.

## References

- [MiraBox StreamDock Device SDK](https://github.com/MiraboxSpace/StreamDock-Device-SDK), device definitions and firmware variants. See MIRABOX-LICENSE.txt.

- [Bitfocus MiraBox Stream Dock surface](https://github.com/bitfocus/companion-surface-mirabox-stream-dock), HID framing, N3 controls and device references. See BITFOCUS-LICENSE.txt.
- [Stream Dock N3 for Linux](https://github.com/asad-albadi/streamdock-n3), including its StreamDock device definitions, for input states, IDs, report dimensions and rotation. See N3-LICENSE.txt.
- Go runtime and standard library license in GO-LICENSE.txt.
