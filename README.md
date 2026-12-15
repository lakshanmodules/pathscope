# Pathscope

A small Windows tool that answers one question about your machine: which copy of `node`, `php`, `python`, `git` and the rest actually runs, and why.

A KStudio tool. V0.10, first test build.

![Commands, light](screenshots/commands-light.png)

## What it does

PATH is a list of folders, and the shell runs the first match it meets. Every folder after that is invisible. So a machine can hold three copies of `node` and run the wrong one for months.

Pathscope reads the machine PATH and the user PATH from the registry, expands the variables, and walks every folder in order. For each command it reports:

- every copy on the machine, with its full path and the version it prints
- which copy wins, and the entry number that decided it
- every copy that exists but never runs, marked shadowed, with the entry that hides it

The PATH order is shown in full, so the answer is visible rather than asserted. Folders that no longer exist are marked. Zero byte reparse points left by the Microsoft Store are named as aliases instead of being reported as installs.

It also checks a command you type in, so a name outside the built in list costs one field.

## The tools

Six small tools sit beside the PATH view, each of which runs only when you press its button.

| Tool | What it reads |
|---|---|
| IP | This machine's adapters and addresses, straight from the network stack |
| DNS | Resolves a name with the resolver this machine is configured to use, and lists those resolvers |
| Ping | ICMP echo through `IcmpSendEcho`, so it needs no admin rights and shows no console window |
| TLS | The certificate a host presents, its issuer, its expiry, days left, and whether the chain verifies |
| JSON | Formats or minifies, and on bad input gives the line and column |
| Port | The local TCP listener table, and whether one port is in use and by which process |

No account, no telemetry, no background service, no admin rights. The only network traffic is a DNS, ping or TLS check that you asked for. Nothing is uploaded.

## The window

One compact window, 900 by 620 by default, 700 by 480 at its smallest. A left rail of three sections, pills for the tools, and one icon button that cycles System, Light and Dark. The window follows the Windows theme when set to System.

`Ctrl Alt P` opens or hides it from anywhere. The close box hides it to the notification area, and `Alt F4` quits. If the hotkey is taken by another app, the About page says so.

Keyboard: `1` `2` `3` move between sections, `Tab` walks the controls, `Enter` presses the focused one, `Up` and `Down` walk the command list, `F5` rescans, `Ctrl C` copies the current result.

## Install and run

Download `pathscope.exe` and run it. There is nothing to install, no runtime to add, and no folder to create.

The exe is not signed. There is no code signing certificate behind this build, so Windows SmartScreen shows "Windows protected your PC" the first time you open it. Choose More info, then Run anyway. Signing costs money and needs an identity check, and this build avoids both.

Requirements: Windows 10 64 bit or later. Nothing else.

## What it does not do

- No webview, no embedded browser, no Electron. It draws its own interface with GDI and uses native edit controls for the two text fields. That is the whole reason it exists in this shape: the free alternative, DevToys 2, runs every code editor inside its own webview instance and has been reported above a gigabyte of memory.
- No background scanning. The scan runs when the window opens or when you press Rescan.
- No writes. It reads PATH, the folder list, the TCP table and the certificate of a host you name, and changes nothing.

## Verified, and not verified

Honest status, because this is a test build.

Verified on the machine that built it:

- `go vet` clean for `windows/amd64`, and 15 tests passing for the scan logic, the JSON tool, the report and the layout.
- The PATH scan, the version probe and the shadowing logic run for real on the build machine. 16 of 28 commands found, 11 PATH entries, 16 shadowed copies.
- The interface is drawn from the same layout code the Windows build uses, rendered to PNG for review: `screenshots/`.
- The exe links only `kernel32` statically and loads the rest at runtime. No browser engine string exists anywhere in the binary.

Not verified:

- The window has not been opened on a Windows machine yet. This build was cross compiled. First run, DPI scaling, the tray icon, the hotkey, the native edit controls and the ICMP path are the parts most likely to need a fix, and the first thing to check is that the window opens and the scan finishes.
- Memory and cold start on Windows are not measured. The same code built for Linux peaks at about 21 MB resident and starts in about 57 ms, including a full PATH scan and one render, which is a proxy, not the Windows figure.

## Build

Go 1.26 or later. No cgo, no external runtime.

```
./build.sh
```

or by hand:

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -H=windowsgui" -o dist/pathscope.exe .
```

The interface can be rendered to PNG on any platform, which is how the screenshots were made:

```
go run . -out /tmp/commands.png -section 0 -theme 1 -w 900 -h 620 -scale 2
```

## Layout of the source

| Path | What lives there |
|---|---|
| `internal/scan` | PATH from the registry, the folder walk, PATHEXT, version probes |
| `internal/tools` | The six tools, and the Win32 calls behind ping and the port table |
| `internal/app` | State, layout and painting, shared by both back ends |
| `internal/uiwin` | The Windows shell: window, GDI canvas, edits, tray, hotkey, clipboard |
| `internal/preview` | The PNG renderer used to check the layout off Windows |

## Licence

MIT. The Inter typeface is under the SIL Open Font License, see `ASSETS-LICENSES.md`.

---

Built for Lakshan I R. Idea, direction and review: Lakshan I R (`lakshanir`).
