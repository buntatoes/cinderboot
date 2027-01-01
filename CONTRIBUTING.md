# Contributing to Cinderboot

Thank you for your interest in contributing to **Cinderboot**! Please read this contributor notice carefully before opening an issue or pull request.

## Contributor Notice & Licensing

- **Code License (LGPL-2.1 / `LGPL-2.1-only`)**: By submitting a pull request, patch, or other contribution to this repository, you agree that your contribution is original work that you have the right to submit and that it will be licensed under the **GNU Lesser General Public License v2.1 (LGPL-2.1)** ([LICENSE](LICENSE)).
- **SPDX Header**: Every new H source file must include `# SPDX-License-Identifier: LGPL-2.1-only` on its first line, and every C shim file must include `/* SPDX-License-Identifier: LGPL-2.1-only */`.
- **Branding & Trademarks**: The **Cinderboot** name, flame-USB logo, icons, and visual identity remain **All Rights Reserved** by **buntatoes**. Forks or derivative distributions must use a distinct name and icon.

## Core Project Rules

1. **Zero Third-Party Dependencies**: Build strictly with the [H compiler and standard library (`h-lang`)](https://github.com/hlangdev/h-lang) plus the minimal OS syscall shims under `native/`. Do not add third-party packages, web/Electron runtimes, prebuilt binary blobs, or external CLI tool requirements.
2. **Linux & Windows Parity**: All changes must remain drive- and mount-agnostic and compile cleanly for both `linux/amd64` and `windows/amd64`.
3. **Hardware Safety First**: Never weaken removable-USB filtering, OS-disk detection, or destructive-write confirmation guards in `src/device` or `src/flash`.
4. **Sanitized Submissions**: Never include personal file paths, local usernames, hostnames, drive serial numbers, credentials, or sensitive environment details in commits, tests, logs, or issue reports.

## Local Development & Verification

Requires the [H toolchain (`h-lang`)](https://github.com/hlangdev/h-lang) and a C11 compiler (`cc`, plus `x86_64-w64-mingw32-gcc` for Windows cross-builds):

```bash
# Hygiene and syntax check
make check

# Run unit tests (uses temporary virtual disk files; no USB hardware needed)
make test

# Build Linux tarball and Windows portable executable into dist/
make package
make build-windows
```

## Pull Request Checklist

- [ ] All commits carry a GitHub-verified commit signature (SSH or GPG).
- [ ] `make check` and `make test` pass with zero warnings or failures.
- [ ] `make build-linux` and `make build-windows` (or `make build-windows-obj`) succeed cleanly.
- [ ] Zero third-party dependencies added.
- [ ] New `.hln` files include `# SPDX-License-Identifier: LGPL-2.1-only` (and `.c` shims `/* SPDX-License-Identifier: LGPL-2.1-only */`).
- [ ] Diff contains no personal paths, local usernames, or sensitive data.

## Security Issues

Do **not** open a public issue or PR for security vulnerabilities. Report them privately via [SECURITY.md](SECURITY.md).

## Development Note

Coding assistants are used for parts of this project; changes are reviewed and tested before release.
