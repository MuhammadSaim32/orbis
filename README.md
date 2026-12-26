# Orbis

**Explore your hardware and system resources using a single CLI.**

Orbis is a system inspection toolkit designed to bring essential system information into one place through a simple command-line interface.

## Features

- **Storage Devices:** List connected storage devices.
- **Device Information:** Display device name, vendor, and model.
- **Storage Capacity:** View total storage capacity.
- **Available Space:** Display remaining storage percentage and available space.

## Installation

Choose one option: download a ready-to-run program below, or [build from source](#build-from-source) to compile it yourself. You do not need Go to run the downloaded program.

Download the latest precompiled binary for Linux x86_64 from [GitHub Releases](https://github.com/MuhammadSaim32/orbis/releases/latest).

Make the downloaded binary executable:

```bash
chmod +x orbis_linux_amd64
```

Run Orbis:

```bash
./orbis_linux_amd64 device
```

### Build from source

Use Linux with Git and a Go toolchain that meets the version in [`go.mod`](go.mod) (currently Go 1.27.4). Go downloads the module dependencies on the first build, unless they are already cached.

```bash
git clone https://github.com/MuhammadSaim32/orbis.git
cd orbis
go build -o orbis .
./orbis device
```

`go build -o orbis .` compiles the Go source code in the current directory into an executable file named `orbis`. The last command runs that file.

The commands below use the downloaded filename. If you built from source, use `./orbis` instead of `./orbis_linux_amd64`.

## Usage

Orbis currently supports the following command:

```bash
./orbis_linux_amd64 device
```

On Windows, build from the repository root with Go and run the device command
in PowerShell:

```powershell
go build -o orbis.exe .
.\orbis.exe device
```

The Windows command uses Windows PowerShell and read-only CIM queries. It
reports each physical disk once. Free space covers associated drive-letter
volumes with known sizes. A disk without such volumes shows N/A. Other
commands that read Linux system files still require Linux.

### Example Output

```text
┌────────────────────────────
│ Name:             sda
│ Vendor:           ATA
│ Model:            ST500LT012-1DG14
│ Size:             465 GB
│ Remaining:        0%
│ Remaining bytes:  0
└────────────────────────────

┌────────────────────────────
│ Name:             sdb
│ Vendor:           ATA
│ Model:            LITEON CV3-CE128
│ Size:             119 GB
│ Remaining:        8%
│ Remaining bytes:  9083
└────────────────────────────
```

*Output will vary depending on your hardware and available storage.*

## Platform Support

| Operating System | Architecture | Support |
|---|---|---|
| Linux | x86_64 (AMD64) | Supported |

## Roadmap

Orbis aims to expand beyond storage inspection and become a general-purpose Linux system inspection toolkit.

- [ ] Process inspection
- [ ] Network port inspection
- [ ] More hardware information
- [ ] Additional system resource monitoring

## Contributing

Contributions, suggestions, and bug reports are welcome.

If you find a bug or have an idea for improving Orbis, feel free to open an issue or submit a pull request.

## Feedback

Found something wrong or have an idea? Open an issue on [GitHub](https://github.com/MuhammadSaim32/orbis/issues).

---

**Orbis v0.1.0** — An early release. Some bugs and edge cases may still exist.
