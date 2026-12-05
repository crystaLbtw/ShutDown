# ShutDown

Program portabil pentru Windows 10/11 care programează oprirea sau repornirea calculatorului. Are interfață grafică și e un singur `.exe`, fără instalare.

*Portable Windows 10/11 app to schedule a PC shutdown or restart. UI in Romanian, Russian and English.*

**Descărcare:** [ShutDown.exe din Releases](https://github.com/crystaLbtw/ShutDown/releases/latest). Îl pornești direct, fără instalare.

Versiunea originală de consolă (C++, Code::Blocks) e în folderul [`legacy/`](legacy/).

## Ce face

- **Oprire** sau **Repornire**
- **Peste** X ore și Y minute, sau **La ora** HH:MM (dacă ora a trecut deja, se ia ziua următoare)
- Butoane rapide: 30 min, 1 oră, 2 ore, 3 ore (programează imediat)
- **Anulează oprirea**: echivalent cu `shutdown /a`. Anulează și o oprire programată din altă parte, de exemplu din `1h.bat`.
- Numărătoare inversă mare peste lună și în titlul ferestrei
- Poți închide programul și oprirea rămâne programată în Windows. La redeschidere, numărătoarea apare din nou.
- **Limbă**: RO / RU / EN
- **Temă**: întunecată sau luminoasă (butonul cu luna/soarele)
- **Fundal**: imaginea cu luna sângerie, pe care o pornești sau o oprești din butonul cu imaginea

Comenzi: rotița mouse-ului peste ore/minute schimbă valoarea. Dacă ții apăsat pe `+` sau `−`, valoarea se schimbă repetat. `Enter` programează, `Esc` închide fereastra.

În spate se folosește `shutdown.exe` din Windows (`/s` sau `/r` cu `/t`), la fel ca în fișierele `.bat`.

## Fișiere create de program

- `ShutDown.ini` lângă exe (limba, tema, fundalul). Dacă folderul nu permite scrierea, fișierul ajunge în `%APPDATA%\ShutDown\`.
- `%TEMP%\ShutDown_crystaL.state`: ora programată, ca numărătoarea să reapară după redeschidere.

Programul nu scrie nimic în registru.

## Compilare

Ai nevoie doar de Go 1.24+ (https://go.dev/dl/). Resursele (iconița, manifestul, informațiile de versiune) sunt deja compilate în `rsrc_windows_amd64.syso`, iar fundalul (`assets/bg.jpg`) e inclus în exe prin `go:embed`.

Pe Windows:

```
build.bat
```

Pe Linux/macOS (cross-compile):

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o ShutDown.exe .
```

Dacă modifici `app.ico`, `app.manifest` sau `app.rc`, refaci `.syso` cu:

```
llvm-windres --target=pe-x86-64 -i app.rc -O coff -o rsrc_windows_amd64.syso
```

## Structura codului

| Fișier | Rol |
|---|---|
| `main.go` | fereastra, mouse/tastatură, logica de programare/anulare (`shutdown.exe`) |
| `ui.go` | layout, teme, desenarea controalelor |
| `render.go` | desenare proprie pe un DIB (forme anti-aliased, umbre de text, scalarea fundalului) |
| `i18n.go` | textele RO / RU / EN |
| `settings.go` | `ShutDown.ini` și starea opririi programate |
| `winapi.go` | apelurile Win32 (user32, gdi32, dwmapi) |
| `assets/bg.jpg` | fundalul, decupat pe centrul lunii |
| `app.manifest` | DPI per monitor, fără drepturi de admin |
| `app.rc`, `app.ico`, `make_icon.py` | iconița și informațiile de versiune |
