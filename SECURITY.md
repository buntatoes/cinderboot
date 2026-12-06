# Security Policy

## Supported Versions

Only the latest published release of **Cinderboot** receives security updates and bug fixes.

| Version | Supported |
| ------- | --------- |
| Latest (`v0.x.x`) | Yes |
| Older releases ( `v0.0.x`) | No |

## Reporting a Vulnerability

Please **do not** report security vulnerabilities through public GitHub issues.

Instead, report vulnerabilities privately using GitHub Security Advisories:

- **Private Vulnerability Report**: https://github.com/buntatoes/cinderboot/security/advisories/new

Please include:
- Affected version and operating system (Linux or Windows).
- Clear steps to reproduce the issue (e.g., privilege elevation, loopback UI, disk selection, or malformed ISO/UDF/WIM parsing).
- Potential impact and any suggested remediation.

Reports will be acknowledged as promptly as possible and addressed in a new release.

## Security Design & Guarantees

- **Minimal Attack Surface**: Built with the [H compiler and standard library (`h-lang`)](https://github.com/buntatoes/h-lang) and small OS syscall shims (`native/cb_os_linux.c`, `native/cb_os_win32.c`), with zero third-party packages, zero bundled third-party bootloaders, and zero external CLI dependencies (`mkfs.*`, `ntfs-3g`, `wimlib`, `7z`, etc.).
- **Privilege Separation**: The desktop UI runs unprivileged and invokes `cinderboot worker` with elevated privileges (`pkexec`/`sudo` on Linux, UAC `runas` on Windows) only for the duration of an active flash operation.
- **Loopback UI Isolation**: The local desktop UI binds strictly to `127.0.0.1` on an ephemeral port, enforces `Host` header validation and a strict `Content-Security-Policy`, and authenticates every API call with a per-session cryptographic random token.
- **Hardware Write Guards**: Cinderboot strictly filters for removable USB devices and rejects internal drives or OS-critical mounts (`/` , `/boot`, `/boot/efi`, `/home`, `C:\`, etc.) before opening any block device for writing.
- **Zero Telemetry**: Cinderboot makes zero outbound network requests and collects no analytics, hardware identifiers, or usage data.
