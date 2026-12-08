<div align="center">
  <img src="assets/icon.svg" alt="Cinderboot" width="110" />

  # Cinderboot

  Cross-platform bootable USB creator for **Linux and Windows** — rewritten from scratch in **[H](https://github.com/buntatoes/h-lang)** (**OSL-2.1**).

  <p>
    <a href="https://github.com/buntatoes/cinderboot/releases/latest"><img src="https://img.shields.io/github/v/release/buntatoes/cinderboot?color=orange&label=release" alt="Release" /></a>
    <a href="https://github.com/buntatoes/cinderboot/releases/latest"><img src="https://img.shields.io/github/downloads/buntatoes/cinderboot/total?color=brightgreen&label=downloads" alt="Downloads" /></a>
    <img src="https://img.shields.io/badge/language-H-brightgreen" alt="Written in H" />
    <img src="https://img.shields.io/badge/platform-Linux%20%7C%20Windows-blue" alt="Platform" />
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-OSL--2.1-blue" alt="OSL-2.1" /></a>
  </p>
</div>

## Why Cinderboot?

- **vs. Rufus**: Rufus is **Windows-only**. Cinderboot runs on both **Linux and Windows**, implements its own GPT, FAT32, UDF 1.02, ISO9660/Rock Ridge/Joliet, WIM splitter, compression (DEFLATE/gzip/bzip2/ZIP), and PNG/GRUB2 theme engine in H, and creates UEFI Secure Boot Windows 10/11 USB drives with zero third-party bootloader blobs.
- **vs. Balena Etcher**: Etcher ships a large Electron runtime without Windows ISO or multiboot support. Cinderboot compiles to a single compact native executable with SHA-256 read-back verification, Linux multi-distro UEFI multiboot, and Windows 10/11 ISO support (`autounattend.xml` customization included).

## Highlights

- **Written in H with Zero Third-Party Packages**: Built with the [H compiler (`h-lang`)](https://github.com/buntatoes/h-lang) plus small C OS syscall shims (`native/cb_os_linux.c`, `native/cb_os_win32.c`). Links only standard OS libraries (`libc`/`libm` on Linux, Win32/UCRT DLLs on Windows) — no Electron, no runtime frameworks, and no `ntfs-3g`, `wimlib`, `7z`, or `mkfs.*` required.
- **Windows 10/11 & Linux ISOs**: Direct raw streaming for hybrid Linux ISOs / `.img` / `.gz` / `.bz2` / `.zip`, multi-distro Linux UEFI multiboot with themed GRUB2 menus, plus UDF 1.02 reading, lossless >4 GiB `install.wim` → `.swm` splitting for FAT32, and optional `autounattend.xml` tweaks (TPM/Secure Boot/RAM bypass, local account `BypassNRO`, BitLocker off, skip OOBE privacy).
- **Safe & Resilient**: Strictly filters for removable USB drives, blocks internal/OS disks, recovers automatically from transient USB I/O stalls, escalates privileges only during flashing (`pkexec`/`sudo` on Linux, UAC on Windows), and supports SHA-256 read-back verification.
- **Desktop UI + CLI in One Binary**: Launch `cinderboot` for the local loopback desktop UI, or use `list`, `inspect`, `flash`, and `verify` from any terminal.

## Quick Start

### Linux (`x86_64`)
```bash
tar -xzf cinderboot-linux-x86_64.tar.gz && cd cinderboot-linux-x86_64
./cinderboot --install
cinderboot
```

### Windows (`x86_64`)
Download `cinderboot-v*-win64.exe` from the [latest release](../../releases/latest) and run it directly (portable, no installer needed).

### CLI
```bash
cinderboot list
cinderboot inspect /path/to/image.iso
cinderboot flash --image /path/to/linux.iso --device /dev/sdX --verify
cinderboot flash --image /path/to/ubuntu.iso --image /path/to/fedora.iso --device /dev/sdX
cinderboot flash --image /path/to/Win11.iso --device /dev/sdX --win-bypass-req --win-bypass-msa
```

## Build from Source

Requires the [H toolchain (`h-lang`)](https://github.com/buntatoes/h-lang) and a C11 compiler (`cc`; plus `x86_64-w64-mingw32-gcc` and the H Windows runtime archive for Windows cross-builds):
```bash
make check
make test
make package
make build-windows
```

## Changelog, Known Issues & Contributing

- **Changelog**: See [CHANGELOG.md](CHANGELOG.md) for release history and changes across versions.
- **Known Issues**: See [KNOWN_ISSUES.md](KNOWN_ISSUES.md) for tracked non-critical limitations.
- **Contributing**: See [CONTRIBUTING.md](CONTRIBUTING.md) for the contributor notice, dependency policy, and PR guidelines.
- **Security**: Report vulnerabilities privately via [GitHub Security Advisories](https://github.com/buntatoes/cinderboot/security/advisories/new) (see [SECURITY.md](SECURITY.md)).

## License

Source code is licensed under **Open Software License v. 2.1 (OSL-2.1)** ([LICENSE](LICENSE)) — by **Buntato**.
The **Cinderboot** name, logo, icons, and branding remain All Rights Reserved.
