<p align="center">
  <img src="resources/icon.png" alt="Plume Launcher icon" width="96">
</p>

<h1 align="center">Plume Launcher</h1>

<p align="center">A desktop Minecraft launcher for managing multiple instances in one place.</p>

<p align="center">
  <img src="https://shieldcn.dev/github/downloads/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=1e1e2e&labelTextColor=ffffff&color=313244&valueColor=ffffff&logoColor=fab387" alt="Downloads">
  <img src="https://shieldcn.dev/github/stars/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=1e1e2e&labelTextColor=ffffff&color=313244&valueColor=ffffff&logoColor=f9e2af" alt="Stars">
  <img src="https://shieldcn.dev/github/forks/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=1e1e2e&labelTextColor=ffffff&color=313244&valueColor=ffffff&logoColor=89b4fa" alt="Forks">
  <img src="https://shieldcn.dev/github/ci/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=1e1e2e&labelTextColor=ffffff&color=313244&valueColor=ffffff&workflow=ci.yml" alt="CI status">
  <img src="https://shieldcn.dev/github/release/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=1e1e2e&labelTextColor=ffffff&color=313244&valueColor=ffffff&logoColor=cba6f7" alt="Latest release">
  <img src="https://shieldcn.dev/github/license/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=1e1e2e&labelTextColor=ffffff&color=313244&valueColor=ffffff&logoColor=89b4fa" alt="License">
</p>

<p align="center">
  <img src="https://shieldcn.dev/badge/Linux-GTK4%2014%2B-313244.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=1e1e2e&labelTextColor=ffffff&color=313244&valueColor=ffffff&logo=linux&logoColor=94e2d5" alt="Linux with GTK 4.14 or later">
  <img src="https://shieldcn.dev/badge/Windows%2010%2B-313244.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=1e1e2e&labelTextColor=ffffff&color=313244&valueColor=ffffff&logo=ri%3AFaWindows&logoColor=0096ef" alt="Windows 10 and later">
</p>

<p align="center">
  <img src="https://shieldcn.dev/badge/Go-1.27.5-313244.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=1e1e2e&labelTextColor=ffffff&color=313244&valueColor=ffffff&logo=go&logoColor=89dceb" alt="Go 1.27.5 or later">
  <img src="https://shieldcn.dev/badge/MyGo-v1.0.0--beta.15-313244.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=1e1e2e&labelTextColor=ffffff&color=313244&valueColor=ffffff&logo=go&logoColor=89dceb" alt="MyGo v1.0.0-beta.15">
</p>

<p align="center">
  <a href="#features">Features</a> |
  <a href="#supported-platforms">Platforms</a> |
  <a href="#installation">Installation</a> |
  <a href="#development">Development</a> |
  <a href="#troubleshooting">Troubleshooting</a> |
  <a href="#contributing">Contributing</a>
</p>

Plume Launcher keeps each Minecraft setup isolated in its own instance, with its
own version, loader, settings, and saves. Create an instance, install the files,
then launch it from the library. The app is a native Go desktop application built
with [MyGo](https://github.com/egoist/mygo); it has no WebView or browser runtime.

## Features

### Instance library

- Create instances for Vanilla, Fabric, or Quilt releases.
- List, search, filter by loader, and sort instances.
- Edit per-instance settings such as RAM limits and Java path.
- Open the instance folder or delete an instance from the library.

### Download and repair

- Install instance files with visible file progress.
- Retry a failed install without recreating the instance.
- Verify installed files and repair broken ones.
- Cancel an active download and return the instance to its prior state.

### Launch and monitor

- Launch an instance and track preparing, running, stopping, crashed, and failed states.
- Stop a running game from the launcher.
- Launch arguments that contain tokens are redacted before logging.

### Accounts

- Play offline with a local profile name.
- Sign in with a Microsoft account through Entra OAuth, using the system browser or a device code.
- Sign in with an Ely.by account through a browser verification page, refresh the session, and sign out.
- Tokens are stored in the OS keyring, not in plain config files.
- Select which account launches an instance.

### Skin and cape

- Upload a skin and choose the Classic or Slim model.
- Equip or hide one of your capes, or reset to the default skin.
- Keep uploaded skins in a local closet and re-apply them later.

### Discord presence

- Show your current activity on Discord with live status and a preview card in settings.
- Presence publishes during gameplay and names the current server when the game log reports one.

### Java runtimes

- Scan the system for installed Java runtimes.
- Add a custom Java executable after validation.
- Set a default Java path used for new instances.
- Validate a Java path against the major version an instance needs.

### Data and settings

- One data root holds accounts, instances, game files, settings, and logs.
- Change the data root with `PLUME_DATA_ROOT` or from settings; the choice is
  stored in `bootstrap.json` and applied on restart.
- Open the data root, game files, or log folder from settings.
- Set default RAM bounds, GPU preference, and an optional launcher wrapper command.

## Supported platforms

| Platform | Requirements | Distribution |
| --- | --- | --- |
| Linux (x86-64) | GTK 4.14 or later | AppImage, portable tarball, DEB, RPM, and Arch PKGBUILD |
| Windows 10 and later (x86-64) | No additional runtime | Portable executable |

Linux packages depend on GTK 4.14 or later and do not require WebKitGTK.
Windows builds are portable executables and need no WebView2 runtime.

## Installation

Download the package for your platform from the
[Plume Launcher releases page](https://github.com/Plume-MC/PlumeLauncher/releases).
The file names below use `*` as a placeholder for the version.

### Linux

For an AppImage:

```bash
chmod +x ./plume-launcher-*-linux-x86_64.AppImage
./plume-launcher-*-linux-x86_64.AppImage
```

Or run the portable tarball without installing:

```bash
tar -xzf ./plume-launcher-*-linux-x86_64.tar.gz
./plume-launcher-*-linux-x86_64/plume-launcher
```

Install a system package with the matching tool:

```bash
sudo apt install ./plume-launcher_*_amd64.deb
sudo dnf install ./plume-launcher-*-1.x86_64.rpm
```

For Arch Linux, build and install from the PKGBUILD attached to the release and
the archive and icons next to it:

```bash
makepkg -si
```

### Windows

Run the downloaded `.exe` portable executable. The current build is unsigned,
so Windows SmartScreen may ask for confirmation.

Verify checksums where a `SHA256SUMS` file is attached to the release:

```bash
sha256sum -c SHA256SUMS
```

### First launch

Add an account, create an instance, install its files, then press Play. If the
game needs a specific Java major version, set it in the instance settings
before launching.

Default data locations:

- Linux: `~/.local/share/PlumeLauncher` or `$XDG_DATA_HOME/PlumeLauncher`
- Windows: `%LOCALAPPDATA%/PlumeLauncher`

### Portable mode

To keep data beside the application instead, create an empty file named
`portable.txt` next to the executable and restart the launcher. The settings
screen shows a portable-mode notice while it is active. Move the app folder to
relocate everything together. Keep the folder somewhere writable; a system
program folder is not a good portable location.

Explicit overrides still win: a custom path argument beats `PLUME_DATA_ROOT`,
which beats portable mode, which beats a saved data root. Signed-in sessions
stay on the machine because tokens live in the OS keyring, so expect
to sign in again after moving portable data to another computer.

## Development

Stack: Go 1.27.5 and MyGo v1.0.0-beta.15 native UI.

### Requirements

- Go 1.27.5 or later
- GTK 4.14 or later for running the app on Linux
- No Bun, Wails, or platform webview runtime

The MyGo version is pinned in `go.mod` and invoked through `go tool mygo`.
Run `make doctor` or `go tool mygo doctor` to check the local toolchain.

Clone the repository and download Go dependencies:

```bash
git clone https://github.com/Plume-MC/PlumeLauncher.git
cd PlumeLauncher
go mod download
```

Run the app in development mode:

```bash
make dev
```

Build packaged output for the host platform into `build/`:

```bash
make build
```

Platform packaging targets:

```bash
make linux          # .deb, .rpm, PKGBUILD, AppImage, and install archive
make package-linux  # same, plus the portable x86_64 tarball
make windows        # portable Windows executable
make all            # Linux and Windows portable builds
make checksums      # write build/SHA256SUMS for built artifacts
```

Run the checks used by the project:

```bash
make check
make check-all
go test ./...
```

Linux builds produce:

- `plume-launcher`, the native executable
- `plume-launcher_${version}_amd64.deb` and `plume-launcher-${version}-1.x86_64.rpm`
- `PKGBUILD` for Arch Linux
- `plume-launcher-${version}-linux-x86_64.AppImage`
- `plume-launcher-${version}-linux-amd64.tar.gz` with `install.sh`
- `plume-launcher-${version}-linux-x86_64.tar.gz` portable tarball
- `SHA256SUMS` for the Linux artifacts

Windows portable builds produce `build/windows-amd64/Plume Launcher.exe`.

## Project layout

- `main.go` composes the MyGo application, window, and services.
- `ui/` contains the native MyGo screens, primitives, theme, and app model.
- `internal/` contains instances, download, launch, Java, auth, metadata, and storage logic.
- `internal/services/` exposes the service facade used by the UI.
- `assets/` contains embedded application assets.
- `resources/icon.png` is the application icon packaged by MyGo.
- `mygo.json` is the source of truth for app metadata and Linux packaging formats.
- `scripts/package-linux.sh` builds the portable Linux tarball and artifact checksums.
- `build/` holds generated packaging output and is not committed.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Game needs another Java version | Set the instance Java path to a runtime with the required major version. |
| Another launcher instance locks the data folder | Close the other window, or point one copy at another data root. |
| Download fails or stalls | Retry the instance, then verify and repair it from the library. |
| Launch ends as crashed or failed | Open the log folder from settings and read the latest game log. |
| Windows app does not open | Check SmartScreen for the unsigned executable, then inspect the launcher logs. No WebView2 runtime is needed. |
| Linux app does not start | Install GTK 4.14 or later (`libgtk-4-1`, `gtk4`). WebKitGTK is not needed. |
| Microsoft session expired | Sign in again. Accounts created before the Entra migration need one new sign-in under the new app ID. |
| Ely.by session expired | Sign in again; the stored token was removed or rejected. |
| Discord Rich Presence does not appear | Enable "Show activity in Discord" in Settings, launch an instance, and keep Discord running. Flatpak/Snap Discord installs are detected automatically. |

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before opening an issue or pull request.
Behavior-changing pull requests should include tests for the affected path and
pass `make check`.

## Disclaimer

Plume Launcher is an independent project. It is not affiliated with, endorsed
by, or connected to Mojang Studios or Microsoft.

## License

Plume Launcher is available under the [MIT License](LICENSE).
