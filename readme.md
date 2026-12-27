# CIA QR Server

A lightweight, standalone Windows application for transferring `.cia` files to a Nintendo 3DS over a local network using QR codes and FBI's Remote Install feature.

Simply drag and drop your `.cia` files onto the executable, scan the generated QR code with FBI, and let the application handle the transfer. Once all downloads are complete, the application closes automatically.

No Python installation, web browser, external QR code generator, or Internet connection is required.

---

## Features

- **Single executable** — No installation or additional application files required.
- **Drag-and-drop support** — Drop `.cia` files directly onto the executable.
- **Native desktop GUI** — Displays the QR code in a dedicated application window.
- **Offline QR generation** — QR codes are generated locally without external services.
- **Automatic LAN IP detection** — No need to enter your PC's or 3DS's IP address.
- **Automatic port selection** — Finds another available port if the preferred port is occupied.
- **Multiple file support** — Automatically advances to the next QR code after each download.
- **Folder support** — Accepts folders containing `.cia` files.
- **Real-time transfer progress** — Displays download progress and transferred file sizes.
- **HTTP byte-range support** — Supports partial downloads and range-based requests.
- **Automatic shutdown** — Closes the HTTP server and application window after all downloads are complete.
- **Configurable shutdown delay** — Customize how long the application waits before exiting.
- **Unicode filename support** — Supports filenames containing spaces and international characters.
- **Embedded application icon** — Includes multi-resolution Windows icons and an embedded GUI icon.
- **Portable** — Run the executable from any directory without installation.
- **No console window** — Runs as a Windows GUI application.
- **No temporary browser profiles or QR image files** — QR codes are generated entirely in memory.

## Requirements

### Windows PC

- Windows 10 or Windows 11 (64-bit).
- A working local network connection.
- Permission to accept incoming connections on your private network.
- Graphics drivers compatible with the Fyne desktop GUI.

### Nintendo 3DS

- A Nintendo 3DS family system with FBI installed.
- A working Wi-Fi connection.
- Sufficient free space on the SD card.

Both the Windows PC and Nintendo 3DS must be connected to the same local network.

The PC may use either Ethernet or Wi-Fi, provided both devices can communicate with each other.

## Download and Installation

Download the executable from the latest release.

```text
CIA-QR-Server.exe
```

No installation is necessary. Place the executable in any convenient location, such as your desktop.

You may freely rename the executable. The application automatically detects its current filename at runtime.

The application icon is embedded directly into the executable. No separate `.ico`, `.png`, configuration, or resource files are required.

## Usage

### Transfer a Single CIA File

1. Locate the `.cia` file you want to install.
2. Drag and drop the file onto `send_cia_QR.exe`.
3. Wait for the CIA QR Server window to appear.
4. Open **FBI** on your Nintendo 3DS.
5. Navigate to:

   ```text
   FBI
   └── Remote Install
       └── Scan QR Code
   ```

6. Scan the QR code displayed on your PC.
7. Confirm the installation in FBI.
8. Wait for the download to complete.

CIA QR Server automatically closes after the download finishes and the configured shutdown delay expires.

FBI can continue completing the installation on the 3DS.

### Transfer Multiple CIA Files

Select multiple `.cia` files in Windows Explorer and drag them onto the executable simultaneously.

For example:

```text
Application A.cia
Application B.cia
Application C.cia
```

CIA QR Server displays a separate QR code for each file.

After the first file finishes downloading, the application automatically displays the QR code for the next file.

Scan each successive QR code using FBI.

```text
Start CIA QR Server
         │
         ▼
Display QR Code — File 1 of 3
         │
    Download complete
         │
         ▼
Display QR Code — File 2 of 3
         │
    Download complete
         │
         ▼
Display QR Code — File 3 of 3
         │
    Download complete
         │
         ▼
Wait for shutdown delay
         │
         ▼
Close server and exit
```

> **Note:** Multiple files require separate QR scans. The application automatically advances to the next QR code, but each installation must still be initiated and confirmed through FBI.

### Transfer a Folder

Drag a folder containing `.cia` files onto the executable.

For example:

```text
CIA Files/
├── Application A.cia
├── Application B.cia
├── Application C.CIA
├── README.txt
└── Subfolder/
    └── Application D.cia
```

The application will include:

```text
Application A.cia
Application B.cia
Application C.CIA
```

The following are ignored when scanning a folder:

- Files without a `.cia` extension.
- Subdirectories.
- Files contained inside subdirectories.
- Duplicate file paths.

Folder scanning is non-recursive, and `.cia` extension matching is case-insensitive.

### Launch Without Files

If the executable is opened without any files or folders, a window displays instructions explaining how to start a transfer.

The message automatically reflects the actual executable filename, even if the executable has been renamed.

### Stop a Transfer Manually

Click **Stop Server** or close the application window to stop the HTTP server and exit the application.

> **Warning:** Manually closing CIA QR Server during an active transfer may interrupt the download on the 3DS.

## Application Window

The application displays the following information:

- QR code for the current CIA file.
- Local HTTP download address.
- Current filename.
- File size.
- Current file number and total number of files.
- Transfer progress bar.
- Transferred data size.
- Connection and transfer status.
- Automatic shutdown countdown.

Example layout:

```text
┌──────────────────────────────────────────────────┐
│ CIA QR Server                             ─ □ × │
├──────────────────────────────────────────────────┤
│                                                  │
│                 CIA QR Server                    │
│                                                  │
│        FBI → Remote Install → Scan QR Code       │
│                                                  │
│              ┌──────────────────┐                │
│              │                  │                │
│              │                  │                │
│              │     QR CODE      │                │
│              │                  │                │
│              │                  │                │
│              └──────────────────┘                │
│                                                  │
│            http://192.168.1.50:8080/             │
│                                                  │
│  ──────────────────────────────────────────────  │
│                                                  │
│                  File 1 of 3                     │
│                Application.cia                   │
│                  256.00 MiB                      │
│                                                  │
│  ████████████████████░░░░░░░░░░░░░░░░░░░  50%    │
│                                                  │
│       Transferring: 128.00 MiB / 256.00 MiB      │
│                                                  │
│                 [ Stop Server ]                  │
│                                                  │
└──────────────────────────────────────────────────┘
```

*Illustrative layout. The actual appearance may vary depending on the Windows display settings, DPI scaling, and application theme.*

## Automatic Shutdown

By default, CIA QR Server waits **5 seconds** after all selected CIA files have been fully transferred before shutting down.

The application then:

1. Stops accepting new HTTP connections.
2. Shuts down the HTTP server.
3. Releases the network port.
4. Closes the application window.
5. Terminates the application process.

No background server is intentionally left running.

### Download Completion vs. Installation Completion

CIA QR Server monitors the HTTP transfer from the PC to the 3DS.

It can determine when all file data has been successfully written to the HTTP connection, but it cannot determine when FBI has finished installing the title or writing the data to the SD card.

The application may therefore close while FBI is still completing the installation.

This is expected behavior.

The default five-second shutdown delay provides a short grace period after the transfer finishes.

### Interrupted Downloads

If a download is interrupted before completion, the application remains open and waits for another request.

Successfully written byte ranges are tracked to prevent overlapping or repeated requests from incorrectly increasing the reported download coverage.

Whether a download resumes from its previous position or restarts depends on the behavior of the receiving client.

## Configuration

CIA QR Server works without any configuration.

Optional settings are available through command-line arguments and environment variables.

### Default Settings

| Setting                  | Default                                |
| ------------------------ | -------------------------------------- |
| LAN IPv4 address         | Automatically detected                 |
| Starting HTTP port       | `8080`                                 |
| Port search limit        | 50 ports, including the requested port |
| Automatic shutdown       | Enabled                                |
| Shutdown delay           | 5 seconds                              |
| QR code generation       | Local and offline                      |
| Multiple file mode       | Sequential QR codes                    |
| Folder scanning          | Non-recursive                          |
| Supported file extension | `.cia`                                 |
| Network protocol         | HTTP over IPv4                         |

### Command-Line Arguments

| Argument                | Description                                                  |
| ----------------------- | ------------------------------------------------------------ |
| `--ip ADDRESS`          | Manually specify the PC's LAN IPv4 address.                  |
| `--port PORT`           | Specify the preferred HTTP server port.                      |
| `--close-delay SECONDS` | Specify the delay before automatic shutdown.                 |
| `--no-auto-close`       | Keep the application running after all downloads complete.   |
| `--`                    | End command-line option parsing and treat subsequent arguments as file paths. |

Command-line options must appear before file and folder paths.

### Basic Usage

```cmd
CIA-QR-Server.exe "D:\CIA Files\Application.cia"
```

### Multiple Files

```cmd
CIA-QR-Server.exe "D:\CIA Files\First.cia" "D:\CIA Files\Second.cia"
```

### Folder

```cmd
CIA-QR-Server.exe "D:\CIA Files"
```

### Specify a LAN IP Address

```cmd
CIA-QR-Server.exe --ip 192.168.1.50 "D:\CIA Files\Application.cia"
```

The specified address must belong to a network interface on the PC.

### Specify an HTTP Port

```cmd
CIA-QR-Server.exe --port 9000 "D:\CIA Files\Application.cia"
```

### Let Windows Select an Available Port

```cmd
CIA-QR-Server.exe --port 0 "D:\CIA Files\Application.cia"
```

### Change the Shutdown Delay

Wait 10 seconds before automatically exiting:

```cmd
CIA-QR-Server.exe --close-delay 10 "D:\CIA Files\Application.cia"
```

### Disable the Shutdown Delay

```cmd
CIA-QR-Server.exe --close-delay 0 "D:\CIA Files\Application.cia"
```

Keeping the default five-second delay is recommended.

### Disable Automatic Shutdown

```cmd
CIA-QR-Server.exe --no-auto-close "D:\CIA Files\Application.cia"
```

The application continues serving files until the user manually closes it.

### Combine Multiple Options

```cmd
CIA-QR-Server.exe --ip 192.168.1.50 --port 9000 --close-delay 10 "D:\CIA Files"
```

## Environment Variables

Environment variables allow you to customize the application without modifying or recompiling its source code.

| Variable             | Default   | Description                             |
| -------------------- | --------- | --------------------------------------- |
| `CIA_QR_IP`          | Automatic | Override the detected LAN IPv4 address. |
| `CIA_QR_PORT`        | `8080`    | Set the preferred HTTP server port.     |
| `CIA_QR_AUTO_CLOSE`  | `1`       | Enable or disable automatic shutdown.   |
| `CIA_QR_CLOSE_DELAY` | `5`       | Set the shutdown delay in seconds.      |

Command-line arguments take precedence over environment variable defaults.

### Example

```cmd
set CIA_QR_IP=192.168.1.50
set CIA_QR_PORT=9000
set CIA_QR_AUTO_CLOSE=1
set CIA_QR_CLOSE_DELAY=10

CIA-QR-Server.exe "D:\CIA Files\Application.cia"
```

Automatic shutdown can be disabled using any of the following values:

```text
0
false
no
off
```

These values are case-insensitive.

Environment variables configured using `set` apply only to the current Command Prompt session and processes launched from it.

## Optional Batch Launcher

A batch launcher is not required. However, it can be useful if you want to apply custom settings while retaining drag-and-drop functionality.

Create a file named `send_cia_QR.cmd` alongside the executable:

```bat
@echo off
setlocal EnableExtensions DisableDelayedExpansion

set "PROGRAM=%~dp0send_cia_QR.exe"

rem Optional configuration
set "CIA_QR_PORT=8080"
set "CIA_QR_CLOSE_DELAY=5"
set "CIA_QR_AUTO_CLOSE=1"

rem Uncomment to override automatic IP detection.
rem set "CIA_QR_IP=192.168.1.50"

if not exist "%PROGRAM%" (
    echo ERROR: Application executable not found.
    pause
    exit /b 1
)

start "" "%PROGRAM%" -- %*

endlocal
exit /b 0
```

The directory should contain:

```text
CIA QR Server/
├── send_cia_QR.exe
└── send_cia_QR.cmd
```

Drag files onto the `.cmd` launcher instead of the executable to use these settings.

If you rename the executable, update the `PROGRAM` variable in the batch launcher accordingly.

## Network Information

### Automatic IP Detection

CIA QR Server automatically determines the PC's LAN IPv4 address using the operating system's network routing information.

For example:

```text
192.168.1.50
```

No external IP lookup or online QR generation service is required.

If automatic detection selects an incorrect network interface, use the `--ip` argument or the `CIA_QR_IP` environment variable.

### Automatic Port Selection

The application attempts to use port `8080` by default.

If that port is unavailable, it tries subsequent ports until an available port is found, up to the configured search limit.

For example:

```text
8080    Unavailable
8081    Unavailable
8082    Available
```

The generated QR code automatically uses the actual selected port:

```text
http://192.168.1.50:8082/
```

### HTTP Download Addresses

For a single file, the QR code contains the server's root URL:

```text
http://192.168.1.50:8080/
```

For multiple files, each file receives a separate indexed download URL:

```text
http://192.168.1.50:8080/f/0.cia
http://192.168.1.50:8080/f/1.cia
http://192.168.1.50:8080/f/2.cia
```

The QR code does not need to contain the original filename, allowing filenames with spaces, special characters, and international characters.

### HTTP Features

The built-in HTTP server supports:

- HTTP `GET` requests.
- HTTP `HEAD` requests.
- Single HTTP byte-range requests.
- `Content-Length` headers.
- `Content-Disposition` headers.
- `Accept-Ranges` headers.
- `206 Partial Content` responses.
- `416 Range Not Satisfiable` responses.
- Streaming large files directly from disk.
- Tracking overlapping and repeated byte ranges.

HTTP `HEAD` requests do not count as completed downloads.

### FBI Port 5000

CIA QR Server does not use FBI's direct-send port `5000`.

Instead, it starts a temporary HTTP server on the PC and allows FBI to download files using a scanned QR code.

The IP address of the Nintendo 3DS does not need to be entered manually.

## Windows Firewall

The first time CIA QR Server starts, Windows Defender Firewall may display a network access prompt.

Allow the application to communicate on **Private networks**.

Public network access is not recommended.

If the firewall prompt was dismissed:

1. Open **Windows Security**.
2. Select **Firewall & network protection**.
3. Select **Allow an app through firewall**.
4. Click **Change settings**.
5. Locate CIA QR Server or add the executable manually.
6. Enable access on private networks.

Router port forwarding is not required.

Do not disable Windows Firewall to use this application.

## Troubleshooting

### FBI cannot connect to the server

Check that:

- The PC and 3DS are connected to the same local network.
- The PC's displayed IP address is correct.
- Windows Firewall permits incoming private network connections.
- The application window remains open.
- The router does not have wireless client isolation enabled.
- The 3DS is not connected to an isolated guest Wi-Fi network.
- A VPN is not interfering with local network communication.

### The wrong IP address appears in the QR code

Computers with multiple network adapters, VPNs, virtual machines, or virtual network interfaces may select an unintended IP address.

Open Command Prompt and run:

```cmd
ipconfig
```

Locate the IPv4 address of your active Ethernet or Wi-Fi adapter.

Then specify that address manually:

```cmd
send_cia_QR.exe --ip 192.168.1.50 "D:\CIA Files\Application.cia"
```

### FBI cannot scan the QR code

- Increase the PC display brightness.
- Avoid reflections and glare.
- Ensure the entire QR code is visible.
- Adjust the distance between the 3DS camera and the screen.
- Keep the camera steady.
- Clean the 3DS camera lens.
- Make sure you are using FBI's **Remote Install → Scan QR Code** option.

### The application does not close automatically

Verify that:

- Every selected CIA file has been fully downloaded.
- No transfer remains active.
- No download was interrupted.
- Automatic shutdown has not been disabled.
- The configured shutdown delay has expired.

When transferring multiple files, the application remains open until all selected files have completed.

### The application closes before FBI finishes installing

This is expected.

CIA QR Server monitors the HTTP download, not the installation process inside FBI.

Once the file transfer has completed, FBI can continue processing the installation independently.

If necessary, increase the shutdown delay:

```cmd
send_cia_QR.exe --close-delay 15 "D:\CIA Files\Application.cia"
```

### The transfer stops partway through

- Check the Wi-Fi connection.
- Keep both devices powered on.
- Prevent the PC from entering sleep mode.
- Do not move, rename, delete, or modify the CIA file during a transfer.
- Verify that the SD card has sufficient free space.
- Retry the installation through FBI.

If the application remains in an interrupted state and the client cannot reconnect, restart CIA QR Server and scan the new QR code.

### Another client is using this transfer session

The first client initiating a valid file GET request becomes associated with the transfer session.

Opening the displayed download URL on another device may cause that device to become the active client.

Close and restart CIA QR Server, then scan the QR code directly through FBI.

### No CIA files were found

Make sure the selected files:

- Have a `.cia` extension.
- Are accessible and readable.
- Are not empty.
- Are located directly inside a dropped folder rather than a nested subdirectory.

CIA QR Server validates file extensions and basic file accessibility. It does not validate the internal structure or authenticity of CIA packages.

### The executable displays an incorrect icon

Windows Explorer may cache an older executable icon after an application update.

Try:

- Refreshing the folder.
- Moving the executable into another directory.
- Temporarily renaming the executable.
- Restarting Windows Explorer.

Application icons are embedded during compilation and do not depend on external icon files.

### Windows SmartScreen displays a warning

An unsigned executable or a newly released executable may trigger a Microsoft Defender SmartScreen warning.

Verify that the executable was obtained from a trusted source before running it. If preferred, build the application directly from its source code.

## Privacy and Security

CIA QR Server is designed for temporary file transfers over a trusted local network.

- QR codes are generated locally.
- CIA files are streamed directly from the PC.
- No external QR generation service is used.
- No cloud storage is required.
- No browser profile is created.
- No temporary QR image file is created.
- No user account is required.
- No application telemetry is implemented.
- Only selected CIA files are mapped to download endpoints.
- Arbitrary filesystem browsing is not provided.
- The HTTP server binds to the selected IPv4 address.
- Download tracking is associated with the first client initiating a GET transfer.

The application uses standard HTTP without encryption or authentication.

The client IP restriction is intended to prevent transfer accounting from being mixed between different devices. It is not a substitute for authentication.

Use the application only on trusted local networks. Do not expose the HTTP server directly to the Internet or configure router port forwarding for it.

## Building From Source

### Build Requirements

- Windows 10 or Windows 11 (64-bit).
- Go 1.24 or newer, subject to the requirements of the selected dependencies.
- MSYS2 UCRT64.
- MinGW-w64 GCC.
- GNU Windows resource compiler (`windres`).
- Windows PowerShell for optional icon checksum verification.
- Internet access for downloading build dependencies when not already cached.

The compiled application does not require the Go development environment or Internet access for normal operation.

### Dependencies

| Dependency                                             | Purpose                                               |
| ------------------------------------------------------ | ----------------------------------------------------- |
| [Go](https://go.dev/)                                  | Application programming language and standard library |
| [Fyne](https://fyne.io/)                               | Desktop graphical user interface                      |
| [go-qrcode](https://github.com/skip2/go-qrcode)        | Offline QR code generation                            |
| [MSYS2](https://www.msys2.org/)                        | Windows build toolchain                               |
| [GNU Binutils](https://www.gnu.org/software/binutils/) | Windows executable resource compilation               |

### Project Structure

```text
CIA-QR-Go/
│
├── assets/
│   ├── CIA-QR-Server.ico
│   ├── CIA-QR-Server-512.png
│   └── icon-manifest.json
│
├── main.go
├── files.go
├── network.go
├── server.go
├── gui.go
├── icon.go
├── resource.rc
├── build.cmd
├── go.mod
├── go.sum
├── README.md
│
└── dist/
    └── send_cia_QR.exe
```

### Source File Overview

| File          | Description                                                  |
| ------------- | ------------------------------------------------------------ |
| `main.go`     | Application entry point, configuration, startup, and lifecycle management. |
| `files.go`    | CIA file validation, folder scanning, duplicate detection, and file size formatting. |
| `network.go`  | LAN IPv4 detection and available HTTP port selection.        |
| `server.go`   | HTTP file streaming, byte-range handling, and transfer completion tracking. |
| `gui.go`      | Desktop GUI, QR generation, progress monitoring, and automatic shutdown. |
| `icon.go`     | Embeds the PNG application icon using Go's `embed` package.  |
| `resource.rc` | Windows executable icon and application version information. |
| `build.cmd`   | Automated Windows x64 build script.                          |
| `go.mod`      | Go module definition and dependency versions.                |
| `go.sum`      | Go dependency checksums.                                     |
| `assets/`     | Application artwork and icon manifest.                       |
| `dist/`       | Compiled release executable.                                 |

### 1. Install Go

Download and install Go from:

https://go.dev/dl/

Verify the installation:

```cmd
go version
```

### 2. Install MSYS2

Download and install MSYS2 from:

https://www.msys2.org/

Open the **MSYS2 UCRT64** terminal and install the required build tools:

```bash
pacman -S --needed mingw-w64-ucrt-x86_64-gcc mingw-w64-ucrt-x86_64-binutils
```

Add the following directory to your Windows `PATH` if necessary:

```text
C:\msys64\ucrt64\bin
```

Verify the installation from a new Command Prompt:

```cmd
gcc --version
windres --version
```

### 3. Install Go Dependencies

Open Command Prompt inside the project directory.

If the repository already contains `go.mod` and `go.sum`, run:

```cmd
go mod download
go mod tidy
```

If creating the project from scratch:

```cmd
go mod init cia-qr-transfer
go get fyne.io/fyne/v2@latest
go get github.com/skip2/go-qrcode@latest
go mod tidy
```

Fyne 2.6 or newer is required for the `fyne.Do()` GUI dispatch mechanism used by the application.

### 4. Automatic Build

Double-click:

```text
build.cmd
```

Alternatively, execute it from Command Prompt:

```cmd
build.cmd
```

The build script automatically:

1. Checks the required development tools.
2. Verifies the application resource files.
3. Verifies icon checksums when the manifest is available.
4. Resolves Go dependencies.
5. Formats and checks the Go source code.
6. Compiles the Windows executable resources.
7. Builds the Windows GUI executable.
8. Removes intermediate resource files.

The resulting executable is written to:

```text
dist\send_cia_QR.exe
```

### 5. Manual Build

To build the application manually, open Command Prompt inside the project directory.

Configure the build environment:

```cmd
set CGO_ENABLED=1
set GOOS=windows
set GOARCH=amd64
```

Create the output directory:

```cmd
if not exist dist mkdir dist
```

Compile the Windows icon and version resources:

```cmd
windres -F pe-x86-64 -O coff -i resource.rc -o resource_windows_amd64.syso
```

Build the application:

```cmd
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o "dist\send_cia_QR.exe" .
```

Optionally remove the intermediate resource file after compilation:

```cmd
del resource_windows_amd64.syso
```

> **Important:** The `.syso` resource must exist when `go build` is executed for the Windows executable icon and version information to be embedded.

### Build Flags

| Flag              | Purpose                                                      |
| ----------------- | ------------------------------------------------------------ |
| `-buildvcs=false` | Disables automatic version control metadata stamping.        |
| `-trimpath`       | Removes local filesystem paths from the compiled application. |
| `-s`              | Omits the symbol table and associated debugging information. |
| `-w`              | Omits DWARF debugging information.                           |
| `-H=windowsgui`   | Builds a Windows GUI application without a console window.   |
| `-o`              | Specifies the output executable filename.                    |

### Development and Debugging

Run the application directly from source:

```cmd
go run . "D:\CIA Files\Application.cia"
```

Build a development executable with console output and debugging information enabled:

```cmd
go build -o "CIA-QR-Server-Debug.exe" .
```

Run static analysis:

```cmd
go vet ./...
```

Run available Go tests:

```cmd
go test ./...
```

Before distributing a release build, verify operation on a clean Windows installation and test transfers with a physical Nintendo 3DS running FBI.

## Embedded Application Icons

CIA QR Server uses two embedded application icon resources.

### Windows Executable Icon

```text
assets/CIA-QR-Server.ico
```

Compiled into the Windows executable resource section using `windres`.

The ICO contains ten resolutions designed for different Windows display settings and DPI scaling levels.

| Resolution | Artwork variant | Encoding |
| ---------- | --------------- | -------- |
| 16 × 16    | Micro           | DIB      |
| 20 × 20    | Micro           | DIB      |
| 24 × 24    | Micro           | DIB      |
| 32 × 32    | Micro           | DIB      |
| 40 × 40    | Compact         | DIB      |
| 48 × 48    | Compact         | DIB      |
| 64 × 64    | Compact         | DIB      |
| 96 × 96    | Medium          | DIB      |
| 128 × 128  | Medium          | DIB      |
| 256 × 256  | Full            | PNG      |

The original multi-resolution ICO is preserved during resource compilation rather than regenerated from a single image.

### GUI Application Icon

```text
assets/CIA-QR-Server-512.png
```

The 512 × 512 PNG is embedded directly into the Go application using the built-in `embed` package.

```go
//go:embed assets/CIA-QR-Server-512.png
var iconPNG []byte
```

This provides the application artwork used by Fyne without requiring a separate image file at runtime.

### Icon Integrity Verification

The optional `assets/icon-manifest.json` file contains:

- Original icon filenames.
- ICO file size.
- Individual icon frame resolutions.
- Individual icon frame encodings.
- SHA-256 checksums.
- PNG export information.

The automated build script compares the ICO and PNG file checksums against the manifest before compilation.

If you intentionally replace the application artwork, update the manifest to match the new resources.

### Executable Version Information

Application version metadata is defined in `resource.rc`.

The default resource configuration includes:

| Property          | Value           |
| ----------------- | --------------- |
| File description  | CIA QR Server   |
| Product name      | CIA QR Server   |
| File version      | 1.0.0.0         |
| Product version   | 1.0.0.0         |
| Original filename | send_cia_QR.exe |
| Internal name     | send_cia_QR     |

This information can be viewed through:

```text
Right-click executable → Properties → Details
```

## Frequently Asked Questions

### Do I need to install Python?

No. CIA QR Server is compiled into a standalone Windows executable.

### Do I need to install Go?

No. Go is only required when building the application from source.

### Does the application require a web browser?

No. The QR code and transfer information are displayed in a dedicated desktop GUI window.

### Does the application require an Internet connection?

No. QR generation and file transfers operate locally.

The PC and 3DS must still be connected to a network that allows communication between them.

### Do I need to enter my 3DS IP address?

No. FBI initiates the connection by scanning the QR code.

### Can I rename the executable?

Yes. The executable can be renamed without recompiling it.

The application automatically detects its current executable filename when displaying startup instructions.

### Can I transfer multiple CIA files at once?

You can select and queue multiple files at once. Each file is presented as a separate QR code and transferred individually.

### Can I transfer large CIA files?

Yes. Files are streamed directly from disk rather than loaded entirely into memory.

File sizes, transfer counters, and byte offsets use 64-bit integers.

### Can I delete the original CIA file after starting the server?

Do not delete, rename, move, or modify the original CIA file until its transfer has completed.

### Does CIA QR Server delete CIA files after downloading them?

No. The original files remain on your PC.

### Can I run multiple instances?

Yes, provided each instance can bind to an available network port.

Automatic port selection allows additional instances to select different ports.

### Can I transfer files to multiple 3DS systems simultaneously?

Each application instance associates its transfers with a single client IP address.

For multiple 3DS systems, use separate application instances with different download addresses.

### Why does the application close automatically?

Automatic shutdown is intentional. The temporary HTTP server is no longer needed after all selected files have been downloaded.

Use `--no-auto-close` if you want to keep the server running.

### Are the icon files required alongside the executable?

No. Both the Windows executable icon and the GUI application icon are embedded during compilation.

### Does the application modify CIA files?

No. CIA QR Server reads and transfers files without intentionally modifying their contents.

### Does the application install anything on Windows?

No installer, background service, scheduled task, or startup registration is required.

## Credits and Acknowledgements

CIA QR Server is built using the following open-source projects:

- [Go](https://go.dev/) — Programming language and standard library.
- [Fyne](https://fyne.io/) — Desktop graphical user interface.
- [go-qrcode](https://github.com/skip2/go-qrcode) — Offline QR code generation.
- [MSYS2](https://www.msys2.org/) — Windows development environment.
- [GNU Binutils](https://www.gnu.org/software/binutils/) — Windows resource compilation.

Special acknowledgement to the developers of [FBI](https://github.com/Steveice10/FBI) for providing the Nintendo 3DS Remote Install functionality.

This application is a standalone Go implementation of the original Python-based CIA QR Server workflow.

## Disclaimer

CIA QR Server is an independent file transfer utility and is not affiliated with, endorsed by, or sponsored by Nintendo or the developers of FBI.

The application does not include CIA packages, games, encryption keys, or Nintendo system software.

Use this application only with software and files you are legally authorized to possess, transfer, and install.

Users are responsible for verifying the integrity, compatibility, and safety of the files they install on their devices.

---

**CIA QR Server — Drag. Scan. Transfer.**
