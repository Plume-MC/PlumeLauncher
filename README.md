<p align="center">
  <img src="resources/icon.png" alt="Plume Launcher icon" width="96">
</p>

<h1 align="center">Plume Launcher</h1>

<p align="center">A desktop Minecraft launcher for managing multiple instances in one place.</p>

<p align="center">
  <img src="https://shieldcn.dev/github/downloads/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=22171D&labelTextColor=FFF6EC&color=2E2128&valueColor=FFF6EC&logoColor=FFB627" alt="Downloads">
  <img src="https://shieldcn.dev/github/stars/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=22171D&labelTextColor=FFF6EC&color=2E2128&valueColor=FFF6EC&logoColor=FF4D2E" alt="Stars">
  <img src="https://shieldcn.dev/github/forks/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=22171D&labelTextColor=FFF6EC&color=2E2128&valueColor=FFF6EC&logoColor=C4A9B0" alt="Forks">
  <img src="https://shieldcn.dev/github/ci/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=22171D&labelTextColor=FFF6EC&color=2E2128&valueColor=FFF6EC&workflow=ci.yml" alt="CI status">
  <img src="https://shieldcn.dev/github/release/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=22171D&labelTextColor=FFF6EC&color=2E2128&valueColor=FFF6EC&logoColor=FF4D2E" alt="Latest release">
  <img src="https://shieldcn.dev/github/license/Plume-MC/PlumeLauncher.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=22171D&labelTextColor=FFF6EC&color=2E2128&valueColor=FFF6EC&logoColor=C4A9B0" alt="License">
</p>

<p align="center">
  <img src="https://shieldcn.dev/badge/Linux-GTK4%2014%2B-2E2128.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=22171D&labelTextColor=FFF6EC&color=2E2128&valueColor=FFF6EC&logo=linux&logoColor=FFB627" alt="Linux with GTK 4.14 or later">
  <img src="https://shieldcn.dev/badge/Windows%2010%2B-2E2128.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=22171D&labelTextColor=FFF6EC&color=2E2128&valueColor=FFF6EC&logo=ri%3AFaWindows&logoColor=7DD3FC" alt="Windows 10 and later">
</p>

<p align="center">
  <img src="https://shieldcn.dev/badge/Go-1.27.5-2E2128.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=22171D&labelTextColor=FFF6EC&color=2E2128&valueColor=FFF6EC&logo=go&logoColor=7DD3FC" alt="Go 1.27.5 or later">
  <img src="https://shieldcn.dev/badge/MyGo-v1.0.0--beta.15-2E2128.svg?mode=dark&radius=999&font=geist&split=true&height=28&fontSize=13&labelColor=22171D&labelTextColor=FFF6EC&color=2E2128&valueColor=FFF6EC&logo=go&logoColor=FF4D2E" alt="MyGo v1.0.0-beta.15">
</p>

<p align="center">
  <a href="#features"><img alt="Features" src="https://shieldcn.dev/badge/Features-FF4D2E.svg?mode=dark&radius=999&font=geist&height=26&fontSize=12&color=FF4D2E&valueColor=171016"></a>
  <a href="#supported-platforms"><img alt="Platforms" src="https://shieldcn.dev/badge/Platforms-FF4D2E.svg?mode=dark&radius=999&font=geist&height=26&fontSize=12&color=FF4D2E&valueColor=171016"></a>
  <a href="#installation"><img alt="Installation" src="https://shieldcn.dev/badge/Installation-FF4D2E.svg?mode=dark&radius=999&font=geist&height=26&fontSize=12&color=FF4D2E&valueColor=171016"></a>
  <a href="#development"><img alt="Development" src="https://shieldcn.dev/badge/Development-FF4D2E.svg?mode=dark&radius=999&font=geist&height=26&fontSize=12&color=FF4D2E&valueColor=171016"></a>
  <a href="#troubleshooting"><img alt="Troubleshooting" src="https://shieldcn.dev/badge/Troubleshooting-FF4D2E.svg?mode=dark&radius=999&font=geist&height=26&fontSize=12&color=FF4D2E&valueColor=171016"></a>
  <a href="#contributing"><img alt="Contributing" src="https://shieldcn.dev/badge/Contributing-FF4D2E.svg?mode=dark&radius=999&font=geist&height=26&fontSize=12&color=FF4D2E&valueColor=171016"></a>
</p>

Plume Launcher keeps each Minecraft setup isolated in its own instance, with its
own version, loader, settings, and saves. Create an instance, install the files,
then launch it from the library. The app is a native Go desktop application built
with [MyGo](https://github.com/egoist/mygo); it has no WebView or browser runtime.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/home-dark.png">
    <img src=".github/assets/home-light.png" alt="Plume Launcher library in light and dark themes with a featured instance, instance rail, and instance cards" width="100%">
  </picture>
</p>

## Features

### Interface

- Native Go UI rendered by [MyGo](https://github.com/egoist/mygo), with no webview or browser engine.
- Solar Ember theme with light and dark palettes, Geist typography, borderless cards, scene backgrounds, and reduced-motion-aware transitions.

### Instance library

- Continue Shelf home with a featured instance hero, scene art, 72 px instance rail, and a responsive card grid.
- Create Vanilla, Fabric, or Quilt instances, then search, filter by loader, and sort by Recently played, newest, oldest, or name.
- Cards show the Minecraft version, playtime, and last played time.
- Rename instances, upload a custom icon, edit per-instance settings such as RAM limits, Java path, window mode, and resolution, open the instance folder, or delete an instance with confirmation.

### Local content manager

- Manage an instance's local files from the Content section of its detail sheet: mods, resource packs, shader packs, and datapacks can be listed, enabled or disabled, inspected, and removed.
- Back up, restore, import, and delete worlds; deleting a world backs it up first.
- Add, edit, and remove multiplayer servers in the instance's server list.
- Browse screenshots with previews: open a full viewer with previous/next navigation, thumbnail strip, name/resolution/size info, copy image, open in the default viewer or folder, and delete with confirmation.
- Long content lists and Modrinth search results show 25 items per page with Previous, numbered, Next, and Last page navigation.

### Modrinth browser

- Search Modrinth from an instance's Content tab: browse mods, resource packs, shader packs, and datapacks with a Minecraft version and loader filter (defaulting to the instance's own).
- Install a version with its required dependencies; downloads are hash-verified before they are committed, and files installed from Modrinth are tracked so updates and installed badges stay accurate.
- Install a Modrinth modpack from New Instance → Modrinth: pick a pack and version, edit the instance name, and the pack's client files and overrides become a new instance (packs that need Forge or NeoForge are shown but cannot be installed yet).

### Additional loaders

- Create Vanilla, Fabric, Quilt, Legacy Fabric, Forge, and NeoForge instances from New Instance; loader versions come from the loaders' official metadata.
- Forge and NeoForge installer profiles are resolved from official Maven hosts with checksum verification; install/repair runs verified processor steps in staging with constrained arguments (no shell), and launch uses the resolved loader libraries and arguments. Modern Forge installer profiles (spec 1) are supported; legacy Forge spec 0 and OptiFine are deferred.
- Forge/NeoForge modpacks, Modrinth loader filters, Prism/MultiMC import, and Plume archive round-trip accept the new loaders; unsupported loaders are still rejected explicitly.

### Import and export

- Import a local `.mrpack`, a Plume archive, or a Prism/MultiMC instance (folder or zip) from the library's Import dialog. The dialog validates the source first and shows its format, game version, loader, and file count before committing.
- Every import creates a new instance with a unique slug; failed or cancelled imports remove their staging files and never overwrite existing instances.
- Imported game files are not bundled in archives; after import the instance installs vanilla artifacts through the normal artifact planner.
- Export an instance from its detail sheet as a Plume archive (schema version 1), `.mrpack`, or a Prism/MultiMC-compatible zip. Worlds are opt-in, screenshots and logs are never exported, and settings exclude Java path and wrapper commands.
- `.mrpack` export keeps Modrinth-tracked files as download entries and puts other content/configs in overrides; hosts outside the approved download list are rejected or moved to overrides. Packs or instances needing Forge or NeoForge are rejected with a clear message until loader support lands.

### Download and repair

- Install instance files with visible file progress.
- Retry a failed install without recreating the instance.
- Verify installed files and repair broken ones.
- Cancel an active download and return the instance to its prior state.
- Resume partial files after validating them, so interrupted downloads do not start from zero.

### Launch and monitor

- Launch an instance and track preparing, running, stopping, crashed, and failed states.
- Stop a running game from the launcher.
- Launch arguments that contain tokens are redacted before logging.
- Open the floating Activity panel for Downloads and Console tabs, live logs, and cancel/clear controls. Closing the window while work is running asks for confirmation first.

### Accounts

- Play offline with a local profile name.
- Sign in with a Microsoft account through Entra OAuth, using the system browser or a device code.
- Sign in with an Ely.by account through a browser verification page or password, refresh the session, and sign out.
- Tokens are stored in the OS keyring, not in plain config files.
- Select which account launches an instance, remove saved accounts with confirmation, and see the active account in the top bar.

### Skin and cape

- Preview your skin in a 3D studio, drag to rotate, switch between Classic and Slim models, and toggle Front/Back views.
- Preview capes in 3D, stage changes before applying, discard a preview, or reset to the default skin.
- Keep saved skins and backups in a local closet, re-apply them later, or restore a backup. A loading skeleton covers profile and skin fetching.

<p align="center">
  <img src=".github/assets/menu-skin.png" alt="Skin & Cape studio showing a 3D character preview, model selector, capes, and saved skins" width="100%">
</p>

### Discord presence

- Configure presence in the dedicated Presence tab with live status and an activity preview card.
- Presence publishes during gameplay and names the current server when the game log reports one.
- Flatpak and Snap Discord installations are discovered automatically.

### Java runtimes

- Scan the system for installed Java runtimes, rescan for newly installed runtimes, and add a custom Java executable after validation.
- Set a default Java path used for new instances and validate a path against the major version an instance needs.
- Download official Eclipse Temurin JDKs (25, 21, 17, and 8), pause or resume an in-progress download, and cancel it. Removing a managed runtime asks for confirmation.

### Settings and data

- Settings has five tabs: General, Presence, Java, Data, and About.
- General covers theme (dark or light), renderer (auto, CPU, or GPU; applies after restart), reduced motion (follow system, reduced, or full; saved in `motion.json`), close action, default window mode, GPU preference, resolution, and memory. The RAM slider and 2/4/8 GB presets are capped to the installed RAM (up to 64 GB, with a 16 GB fallback).
- Java covers runtimes, JDK downloads, default Java path, JVM arguments, and an optional wrapper command.
- One data root holds accounts, instances, game files, settings, logs, versions, and assets. Each instance keeps its game files under `instances/<name>/.minecraft`.
- Change the data root with `PLUME_DATA_ROOT` or from settings; the choice is stored in `bootstrap.json` and applied on restart. Open the data root, game files, or log folder from settings.

### First-run setup

On a fresh data root the setup wizard walks through Welcome, Java, Account, and
Ready. Java can be detected or skipped for later, and an account can be created
offline, with Microsoft, or with Ely.by before finishing setup.

## Supported platforms

| Platform | Requirements | Distribution |
| --- | --- | --- |
| Linux (x86-64) | GTK 4.14 or later | AppImage, portable tarball, DEB, RPM, and Arch package |
| Windows 10 and later (x86-64) | No additional runtime | Installer and portable executable |

Linux packages depend on GTK 4.14 or later and do not require WebKitGTK.
Windows builds ship as an installer and a portable executable, and need no
WebView2 runtime.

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

For Arch Linux, install the prebuilt package:

```bash
sudo pacman -U ./plume-launcher-*-1-x86_64.pkg.tar.zst
```

Or build it from the attached `PKGBUILD`: put `PKGBUILD`,
`plume-launcher-*-linux-amd64.tar.gz`, `plume-launcher-256x256.png`, and
`plume-launcher-512x512.png` into one folder, then run:

```bash
makepkg -si
```

On an Arch host, `make arch` builds `plume-launcher-<version>-1-x86_64.pkg.tar.zst`
from the generated `PKGBUILD`; CI builds the same package in an Arch container.

Verify checksums where a `SHA256SUMS` file is attached to the release:

```bash
sha256sum -c SHA256SUMS
```

### Windows

Run `plume-launcher-setup-*.exe` to install Plume Launcher for the current
user, or run `Plume Launcher.exe` directly as a portable executable. The
installer keeps program files in `%LOCALAPPDATA%\Programs\Plume Launcher`
and game data in `%LOCALAPPDATA%\PlumeLauncher`; uninstalling removes the
program and leaves game data in place.

Unsigned builds may trigger Windows SmartScreen; signed builds are produced
from the `windows-signed-release` workflow dispatch with the repository
signing secrets.

### First launch

The setup wizard walks through adding an account and checking Java. After that,
create an instance, install its files, then press Play. If the game needs a
specific Java major version, set it in the instance settings before launching.

Default data locations:

- Linux: `~/.local/share/PlumeLauncher` or `$XDG_DATA_HOME/PlumeLauncher`
- Windows: `%LOCALAPPDATA%/PlumeLauncher`

### Portable mode

Download `plume-launcher-*-windows-x86_64-portable.zip` and extract it to a
writable folder. The zip contains the launcher, `icon.png`, `LICENSE`, and
`portable.txt`, which makes the launcher keep accounts, instances, and game
files in the same folder. Move or delete the whole folder to relocate or
remove everything. A system program folder is not a good portable location.

For the portable `.exe` alone, create an empty file named `portable.txt` next
to it and restart the launcher. The settings screen shows a portable-mode
notice while it is active.

Explicit overrides still win: a custom path argument beats `PLUME_DATA_ROOT`,
which beats portable mode, which beats a saved data root. Signed-in sessions
stay on the machine because tokens live in the OS keyring, so expect
to sign in again after moving portable data to another computer.

## Development

Stack: Go 1.27.5 and MyGo v1.0.0-beta.15 native UI.

### Requirements

- Go 1.27.5 or later
- GTK 4.14 or later for running the app on Linux
- `makepkg` on an Arch host only for the `make arch` target
- No JavaScript toolchain or platform webview runtime

The MyGo version is pinned in `go.mod` and invoked through `go tool mygo`.
Run `make doctor` or `go tool mygo doctor` to check the local toolchain.
The main window targets 1920×1080 and clamps its first size to the primary
display work area (minimum 1280×720 where the display allows it).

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
make package-linux  # same, plus the portable x86_64 tarball and SHA256SUMS
make arch           # build .pkg.tar.zst with makepkg (Arch host)
make windows        # portable Windows executable + NSIS setup
make package-windows # setup + portable zip
make all            # Linux and Windows portable builds
make checksums      # write build/SHA256SUMS for built artifacts
```

Run the checks used by the project:

```bash
make check
make check-all
go test -p 1 -count=1 ./...
```

Linux builds produce:

- `plume-launcher`, the native executable
- `plume-launcher_<version>_amd64.deb` and `plume-launcher-<version>-1.x86_64.rpm`
- `PKGBUILD` for Arch Linux and `plume-launcher-<version>-1-x86_64.pkg.tar.zst` (via `make arch` or CI)
- `plume-launcher-<version>-linux-x86_64.AppImage`
- `plume-launcher-<version>-linux-amd64.tar.gz` with `install.sh`
- `plume-launcher-<version>-linux-x86_64.tar.gz` portable tarball
- `SHA256SUMS` for the Linux artifacts

Windows builds produce `build/windows-amd64/Plume Launcher.exe` and
`build/windows-amd64/plume-launcher-setup-<version>-amd64.exe`.
`make package-windows` also writes
`build/windows-amd64/plume-launcher-<version>-windows-x86_64-portable.zip`.
On Linux, the setup is built only when `makensis` is installed; otherwise it
is skipped.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Game needs another Java version | Set the instance Java path to a runtime with the required major version. |
| Another launcher instance locks the data folder | Close the other window, or point one copy at another data root. |
| Download fails or stalls | Retry the instance, then verify and repair it from the library. |
| Launch ends as crashed or failed | Open the log folder from settings and read the latest game log. |
| Windows app does not open | Check SmartScreen for the unsigned executable, then inspect the launcher logs. No WebView2 runtime is needed. |
| Linux app does not start | Install GTK 4.14 or later (`libgtk-4-1`, `gtk4`). WebKitGTK is not needed. |
| Launcher renders blank or picks the wrong graphics backend | Set `Renderer` to `CPU` in Settings and restart, or launch with `PLUME_RENDERER=cpu`. |
| Microsoft session expired | Sign in again. Accounts created with the older pre-Entra flow need one new sign-in under the new app ID. |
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
