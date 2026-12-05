# ShutDown

A portable Windows 10/11 app for scheduling a PC shutdown or restart. It has a graphical UI and is a single `.exe` with no installer.

**Download:** [ShutDown.exe from Releases](https://github.com/crystaLbtw/ShutDown/releases/latest). Just run it, nothing to install.

The original console version (C++, Code::Blocks) is in the [`legacy/`](legacy/) folder.

## Features

- **Shut down** or **Restart**
- **After** X hours and Y minutes, or **At** a set time HH:MM (if that time has already passed today, the next day is used)
- Quick buttons: 30 min, 1 hour, 2 hours, 3 hours (they schedule right away)
- **Cancel shutdown**: same as `shutdown /a`. It also cancels a shutdown scheduled from anywhere else, such as a `.bat` file.
- Large countdown over the moon and in the window title
- You can close the app and the shutdown stays scheduled in Windows. Reopen the app and the countdown comes back.
- **Language**: Romanian / Russian / English
- **Theme**: dark or light (moon/sun button)
- **Background**: blood-moon image, toggled with the picture button

Controls: the mouse wheel over hours/minutes changes the value. Holding `+` or `−` repeats the change. `Enter` schedules, `Esc` closes the window.

Under the hood it calls the built-in Windows `shutdown.exe` (`/s` or `/r` with `/t`).

## Files the app creates

- `ShutDown.ini` next to the exe (language, theme, background). If that folder isn't writable, it goes to `%APPDATA%\ShutDown\`.
- `%TEMP%\ShutDown_crystaL.state`: the scheduled time, so the countdown can come back after reopening.

Nothing is written to the registry.

## Building

You only need Go 1.24+ (https://go.dev/dl/). The resources (icon, manifest, version info) are precompiled in `rsrc_windows_amd64.syso`. The background (`assets/bg.jpg`) is embedded into the exe with `go:embed`.

On Windows:

```
build.bat
```

On Linux/macOS (cross-compile):

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o ShutDown.exe .
```

If you change `app.ico`, `app.manifest` or `app.rc`, rebuild the `.syso` with:

```
llvm-windres --target=pe-x86-64 -i app.rc -O coff -o rsrc_windows_amd64.syso
```

## Code layout

| File | Purpose |
|---|---|
| `main.go` | window, mouse/keyboard input, scheduling and cancelling (`shutdown.exe`) |
| `ui.go` | layout, themes, drawing the controls |
| `render.go` | custom rendering on a DIB (anti-aliased shapes, text shadows, background scaling) |
| `i18n.go` | RO / RU / EN strings |
| `settings.go` | `ShutDown.ini` and the scheduled-shutdown state |
| `winapi.go` | Win32 calls (user32, gdi32, dwmapi) |
| `assets/bg.jpg` | background, cropped around the moon |
| `app.manifest` | per-monitor DPI, no admin rights |
| `app.rc`, `app.ico`, `make_icon.py` | icon and version info |
