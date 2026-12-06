<p align="center">
  <a href="https://github.com/gigabytegrove/zero1desktop">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="assets/zero1desktop-logo-dark.svg">
      <source media="(prefers-color-scheme: light)" srcset="assets/zero1desktop-logo-light.svg">
      <img src="assets/zero1desktop-logo-light.svg" alt="Zero1Desktop" width="520">
    </picture>
  </a>
</p>

<h1 align="center">Zero1Desktop</h1>

<p align="center"><strong>Your NAS devices, files and storage — in one desktop workspace.</strong><br>
Native Windows and Linux NAS management for Zero1Local appliances.</p>

<!-- GIGABYTE GROVE REPOSITORY BADGES START -->
<p align="center">
  <a href="https://github.com/gigabytegrove/zero1desktop"><img alt="GitHub repository" src="https://img.shields.io/badge/GitHub-Repository-181717?logo=github&logoColor=white"></a>
  <a href="https://github.com/gigabytegrove/zero1desktop/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/gigabytegrove/zero1desktop?style=flat&logo=github&label=Stars"></a>
  <a href="https://github.com/gigabytegrove/zero1desktop/forks"><img alt="GitHub forks" src="https://img.shields.io/github/forks/gigabytegrove/zero1desktop?style=flat&logo=github&label=Forks"></a>
  <a href="https://github.com/gigabytegrove/zero1desktop/issues"><img alt="Open issues" src="https://img.shields.io/github/issues/gigabytegrove/zero1desktop?style=flat&logo=github&label=Issues"></a>
  <a href="https://github.com/gigabytegrove/zero1desktop/releases"><img alt="Latest beta release" src="https://img.shields.io/github/v/release/gigabytegrove/zero1desktop?include_prereleases&style=flat&label=Release"></a>
  <a href="https://paypal.me/gigabytegrove"><img alt="Donate via PayPal" src="https://img.shields.io/badge/Donate-PayPal-0070BA?logo=paypal&logoColor=white"></a>
</p>
<p align="center">
  <a href="https://github.com/gigabytegrove/zero1desktop">Repository</a> · <a href="https://github.com/gigabytegrove/zero1desktop/stargazers">Stars</a> · <a href="https://github.com/gigabytegrove/zero1desktop/forks">Forks</a> · <a href="https://github.com/gigabytegrove/zero1desktop/issues">Issues</a> · <a href="https://github.com/gigabytegrove/zero1desktop/releases">Releases</a> · <a href="https://paypal.me/gigabytegrove">Donate via PayPal</a>
</p>
<!-- GIGABYTE GROVE REPOSITORY BADGES END -->

<p align="center">
  <a href="#installation">Install</a> · <a href="#features">Features</a> · <a href="#connecting-a-nas">Connect a NAS</a> · <a href="#software-updates">Updates</a> · <a href="#documentation">Documentation</a>
</p>

Zero1Desktop brings your Zero1Local appliances together in a native desktop application. Browse shared files, connect network drives, inspect storage health, manage supported RAID operations, control Docker containers and services, and follow NAS tasks without opening a separate browser for every appliance.

**Developed and released by [Gigabyte Grove](https://github.com/gigabytegrove).** Originally created by Brad Trammell.

## Current release

**Latest published beta: [v0.1.0-beta.12](https://github.com/gigabytegrove/zero1desktop/releases/tag/v0.1.0-beta.12)** — December 6, 2026.

> [!IMPORTANT]
> Zero1Desktop is currently in beta. Windows and Linux AMD64 builds have passed automated build and regression checks; live appliance operations, native Windows/Linux behavior and in-place updates still need broader testing. The application uses the NAS's existing permissions and supported operations.

## Installation

Download the appropriate package from [GitHub Releases](https://github.com/gigabytegrove/zero1desktop/releases). You do not need Go, Git, or a development environment to run a published build.

| Platform | Download | Format |
| --- | --- | --- |
| Windows (64-bit) | [Download Windows](https://github.com/gigabytegrove/zero1desktop/releases/download/v0.1.0-beta.12/Zero1Desktop-012971bc8efc-windows-amd64.zip) | Portable ZIP |
| Debian / Ubuntu (64-bit) | [Download Linux DEB](https://github.com/gigabytegrove/zero1desktop/releases/download/v0.1.0-beta.12/Zero1Desktop-012971bc8efc-linux-amd64.deb) | Installable package |
| Linux (64-bit) | [Download Linux portable](https://github.com/gigabytegrove/zero1desktop/releases/download/v0.1.0-beta.12/Zero1Desktop-012971bc8efc-linux-amd64.tar.gz) | Portable archive |

[Release notes](https://github.com/gigabytegrove/zero1desktop/releases/tag/v0.1.0-beta.12) · [SHA-256 checksums](https://github.com/gigabytegrove/zero1desktop/releases/download/v0.1.0-beta.12/SHA256SUMS) · [All releases](https://github.com/gigabytegrove/zero1desktop/releases)

### Windows

1. Download and extract the Windows ZIP into a folder you can write to.
2. Open `Zero1Desktop.exe`.
3. If needed, install the Microsoft Edge WebView2 Runtime required by the native desktop application.
4. Select **Add NAS** or **Scan network** to connect an appliance.

The Windows release is portable; there is no MSI installer. Run it as your normal user.

### Debian / Ubuntu

Run on your Linux desktop, not the NAS or a headless build server:

```bash
wget https://github.com/gigabytegrove/zero1desktop/releases/download/v0.1.0-beta.12/Zero1Desktop-012971bc8efc-linux-amd64.deb
echo 'ec6d5b97e37a24c2d47852a1c66bbbdc5c4ea7f6ed100c9483f89bf397b6ff8b  Zero1Desktop-012971bc8efc-linux-amd64.deb' | sha256sum -c - &&
sudo apt install ./Zero1Desktop-012971bc8efc-linux-amd64.deb
```

Launch **Zero1Desktop** from your application menu, or run `zero1desktop` as your normal desktop user. The package uses GTK 3, WebKitGTK 4.1 and PolicyKit. A graphical desktop session is required.

### Portable Linux

Extract the TAR.GZ into a writable directory and launch `./zero1desktop` from that directory. The compatible GTK/WebKitGTK runtime and desktop session must already be available.

### Upgrading from beta.11 or earlier

Quit the running application using its tray menu and install beta.12 manually once. The repository was renamed in place to `gigabytegrove/zero1desktop`, and updater asset names changed. Older update clients may not recognize the new release. Existing Debian package identity, saved appliances, settings and native credential-vault identifiers are preserved. No NAS upgrade is performed by this desktop installation.

## Features

| Category | What Zero1Desktop provides |
| --- | --- |
| **Appliances** | Local network discovery, manual enrollment, independent sign-in and workspaces for multiple NAS devices |
| **Files** | Shared-folder browsing, file uploads and downloads, folder creation, rename and Move to Recycle Bin |
| **Network shares** | SMB/NFS inventory, Windows SMB drive mapping and reconnect options, Linux GVfs SMB and privileged NFSv3 mounting |
| **Storage** | Physical disk inventory, capacity, RAID health, guarded RAID1 creation and replacement, consistency checks and SMART self-tests |
| **Docker** | Container and image inventory, start/stop/restart, container logs, image pulls and pull-job status, network and volume inventory |
| **Services** | Start, stop, restart, enable and disable supported manageable services |
| **Tasks** | Task status, progress, pause/resume/stop/cancel where permitted, and dismissal of finished tasks |
| **Monitoring** | System, network, hardware, users, backup, protection and notification views |
| **Desktop** | Light/dark/system themes, system tray, optional native credential storage and built-in software updates |

Availability depends on the connected NAS version, hardware, account permissions and supported server endpoints. Management sections without native mutation controls remain read-only; **Full NAS console** opens the appliance's original management interface in your system browser.

### Storage safety

RAID creation is limited to the NAS's Fresh Setup or Clean Takeover workflow, and requires two eligible disks and the exact destructive-operation confirmation. Replacement is available for supported degraded RAID1 arrays. SMART self-tests are limited to active RAID data drives. Zero1Local performs the final device and permission checks.

> [!CAUTION]
> Storage changes can erase data. Verify a separate backup before creating or modifying an array. Do not assume support for arbitrary RAID levels, partitioning or volume creation.

## Connecting a NAS

1. Open Zero1Desktop and select **Add NAS**, or use **Scan network** to discover appliances on your local network.
2. Enter the NAS management address and administrator credentials, including the TOTP code if required.
3. Prefer HTTPS with a trusted certificate. HTTP connections require explicit acknowledgement before credentials are transmitted.
4. Optionally select **Keep me signed in to this NAS** to use your operating system's secure credential vault.
5. Select the appliance to open its Overview, File Manager, Shared Folders, Mapped Drives and NAS management sections.

Credentials and sessions are isolated by appliance. Network share authentication is independent from the NAS web administrator session, and the NAS continues to enforce share permissions.

### Platform support

| Platform | Current distribution and share support |
| --- | --- |
| Windows AMD64 | Published portable application; native SMB mapping and per-share reconnect |
| Linux AMD64 | Published Debian package and portable application; GVfs SMB and NFSv3 with the appropriate client and authorization |
| macOS | Source-level support and Finder SMB launch path only; no published or qualified macOS package |

Windows and macOS NFS mounting, automatic Linux/macOS share reconnect, and signed macOS distribution are not currently delivered. See the [mounting guide](docs/MOUNTING.md).

## Software updates

Open **Settings → Software updates → Check for updates**. Checking for updates does not automatically install anything.

Debian installations use checksum-verified downloads, package identity checks, administrator authorization through PolicyKit and the system package manager. Portable releases use their dedicated updater archives. The update process changes Zero1Desktop, not the NAS operating software.

Published beta assets are verified against SHA-256 manifests. These are integrity checks, not independent publisher signatures. Signed production distribution remains an open milestone.

## Privacy and security

- NAS communication uses a separate authenticated session for each appliance.
- Saved passwords and resumable session cookies are stored only with explicit opt-in through the native credential vault; otherwise sign-in is memory-only. TOTP codes are never stored.
- The desktop service listens on loopback and checks local request origins, host and CSRF token.
- Administrative operations use specific validated NAS API contracts, not arbitrary shell commands or a general-purpose proxy.
- HTTPS certificate validation remains enabled. HTTP requires explicit acknowledgement.
- File transfers through the desktop bridge are limited to 256 MiB per file.

See [Security](docs/SECURITY.md) for the trust boundary. Do not expose NAS management services directly to the public Internet.

## Documentation

| Guide | Description |
| --- | --- |
| [Product identity](docs/PRODUCT-IDENTITY.md) | Product scope and naming compatibility |
| [Architecture](docs/ARCHITECTURE.md) | Desktop service and NAS interaction |
| [Share mounting](docs/MOUNTING.md) | Platform-specific SMB/NFS policies |
| [Security](docs/SECURITY.md) | Authentication and security boundaries |
| [Roadmap](docs/ROADMAP.md) | Development and acceptance milestones |
| [Native build](desktop/README.md) | Development environment and platform builds |
| [Release process](docs/RELEASING.md) | Packaging, verification and publication |
| [Release history](https://github.com/gigabytegrove/zero1desktop/releases) | Published builds and release-specific changes |

## Building from source

Zero1Desktop uses Go 1.26.11 and Wails v3.0.0. The published builds are qualified on a dedicated build host.

```bash
git clone https://github.com/gigabytegrove/zero1desktop.git
cd zero1desktop
node --check internal/companion/ui/app.js
node --check internal/companion/ui/startup.js
node --test tests/*.test.mjs
go mod verify
go test -race -count=1 ./...
go vet ./...
```

For native Linux builds, install the appropriate GTK 3 and WebKitGTK 4.1 development dependencies first, then run:

```bash
cd desktop
CGO_ENABLED=1 go build -tags gtk3 -trimpath -o zero1desktop .
./zero1desktop
```

The [native build guide](desktop/README.md) covers platform-specific requirements. Compiling the application does not replace target-OS and real-NAS testing.

## Help and support

Report bugs and request features through [GitHub Issues](https://github.com/gigabytegrove/zero1desktop/issues). Include your Zero1Desktop version, operating system, NAS model and Zero1Local version, along with a description of the behavior. Remove passwords, session tokens and other private information from logs before posting.

Related project: [Zero1Local](https://github.com/gigabytegrove/zero1local) — the NAS management software that Zero1Desktop connects to.

<p align="center">
  <strong>A Gigabyte Grove project.</strong><br>
  <a href="https://github.com/gigabytegrove">Explore our projects</a> · <a href="https://paypal.me/gigabytegrove">Support development</a>
</p>
