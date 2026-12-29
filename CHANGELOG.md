# Changelog

All notable changes to Cinderboot are documented in this file.

## [Unreleased]

### Added
- Added Linux `curl` installer ([scripts/install.sh](scripts/install.sh)) installing to `/opt/cinderboot` (or `~/.local/opt/cinderboot` with `--user`) with desktop launcher, icon, and Polkit registration, plus Windows PowerShell installer ([scripts/install.ps1](scripts/install.ps1)) and Homebrew tap formula.

### Changed
- Licensed Cinderboot under the **GNU Lesser General Public License v2.1 (LGPL-2.1)** (`LGPL-2.1-only`; see [LICENSE](LICENSE)).
- Added standalone `BSD-3-Clause` vendored HLZ1, LZ4, and Zstandard codecs under `src/compress/hlzip/` (see `src/compress/hlzip/LICENSE`), wired `.hlz`, `.lz4`, and `.zst` image decompression (1 GiB in-memory decode cap) into `src/image/stream.hln`, `src/image/detect.hln`, native/web image pickers (`src/ui/platform.hln`, `native/cb_os_win32.c`, `assets/index.html`), and tests in `tests/hlzip_test.hln`, with no dependency on `hllibs`.

### Fixed
- Copied immutable `StaticArray` parameters to mutable local buffers before calling `.as_slice` in `src/fs/gpt.hln` (`format_guid`) and `src/fs/fat32.hln` (`sfn_to_key`) for current `hlc` mutability checking.
- Removed the obsolete `hl_hostfxr.c` compile and archive steps from `.github/workflows/ci.yml` after `hl_hostfxr.c` was removed from `h-lang/runtime/`.

## v0.1.1

### Fixed
- **Windows raw disk sector alignment:** Padded final `verify_raw_read_back()` reads up to `sector_size` while hashing exact logical image bytes, expanded write chunk buffers by `sector_size` in `raw` and `multiboot` streams so tail sector padding cannot be skipped near chunk boundaries, and sector-aligned GPT partition array reads in `relocate_backup_gpt()` and `parse_gpt_partitions()`.
- **Windows volume locking & system-disk protection:** Introduced `DeviceLock` (`prepare_for_write_lock`) to hold `FSCTL_LOCK_VOLUME` / `FSCTL_DISMOUNT_VOLUME` handles open across the entire flash, verify, and GPT relocation sequence; added `cb_win_find_disk_volumes()` (`FindFirstVolumeW` / `FindNextVolumeW`) to lock unlettered partitions on the target disk; aborted with a clear error when volumes cannot be locked/dismounted; updated `win_map_drive_letters()` to scan all extents in `VOLUME_DISK_EXTENTS` with a 4096-byte buffer and check both `SystemDrive` and `SystemRoot`.
- **Hybrid GPT `cinderboot verify` compatibility:** Added `plan_relocated_gpt_from_head()` and `verify_stream_against_blockdev()` so `cinderboot verify` validates hybrid GPT ISOs whose PMBR, primary GPT header, and backup GPT header were relocated to the physical end of the USB drive (while still verifying the end-of-disk backup GPT header and entries CRC32 and rejecting payload corruption).
- **4Kn (`4096`-byte sector) FAT32 & Multiboot support:** Removed the hardcoded `sector_size != 512` rejection in `format_fat32_with_opts()`, expanded BPB convergence iterations to 8, and sized Multiboot ESP and optional shared data partitions to meet FAT32's 65,525-cluster minimum on 4Kn drives.
- **FAT32 case-insensitive directory deduplication:** Tracked existing lowercase entry names in `FatDirState` (`used_names`) so writing an existing path (such as replacing `AutoUnattend.xml` with `autounattend.xml`) frees the prior cluster chain and updates the existing directory entry in place instead of emitting duplicate VFAT entries.
- **Oversized `.esd` / solid WIM preflight & inspection:** Stopped labeling `sources/install.esd > 4 GiB` and solid LZMS WIMs as auto-splittable in `detect.inspect()`, and added `preflight_iso_fat32()` before drive preparation so oversized non-WIM or solid archives abort before erasing the target USB drive.
- **El Torito UEFI fallback extraction:** Extracted UEFI bootloaders from El Torito EFI boot catalog FAT images into `iso-fat32` targets when the ISO filesystem tree lacks `/EFI/BOOT/BOOT*.EFI`, and updated `detect.inspect()` to report `has_efi` for El Torito-only ISOs.
- **Linux `/proc/mounts` symlink resolution:** Resolved `/dev/disk/by-*` and device symlinks via `realpath` inside `is_device_or_partition()` so both protected-mount checks and pre-flash unmounting detect symlinked mounts.
- **Windows `autounattend.xml` built-in account guard:** Rejected built-in Windows account names (`Administrator`, `Guest`, `DefaultAccount`, `WDAGUtilityAccount`) before flashing instead of emitting invalid `<LocalAccount wcm:action="add">` XML during OOBE.

### Documentation
- Added [KNOWN_ISSUES.md](KNOWN_ISSUES.md) tracking low-severity UI, elevation, and ZIP64 archive edge cases.

## v0.0.7
- Pure-H cross-platform bootable USB creator for Linux and Windows (`raw`, `windows-fat32` with lossless `.wim` splitting, `iso-fat32`, `multiboot` GRUB2 + themes, desktop loopback HTTP/SSE UI, and UAC/`pkexec` privilege elevation).
