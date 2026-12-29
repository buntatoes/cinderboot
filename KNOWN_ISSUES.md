# Known Issues

This document tracks low-severity known issues in Cinderboot.

## UI & Desktop Integration

1. **KDE `kdialog` file filter syntax (`src/ui/platform.hln`)**
   - `pick_image_dialog()` currently passes Qt C++ filter syntax (`"Boot Images (*.iso ...);;All Files (*)"`) to `kdialog --getopenfilename` instead of `kdialog`'s CLI syntax (`"*.iso *.img *.raw *.gz *.bz2 *.zip | Boot Images;;* | All Files"`). On systems using `kdialog`, default filters may hide valid images unless the user switches to All Files or `zenity` is used.

2. **UI window close during active Windows UAC flash (`src/ui/server.hln`, `src/elevate/elevate.hln`)**
   - When `/api/quit` is triggered while an elevated Windows worker is running, `ServerState.trigger_shutdown()` closes the HTTP listener after ~100 ms, which can exit the unprivileged UI host process before `run_flash_windows()` wakes from its 150 ms polling loop to write the cancel sentinel file for the elevated worker.

3. **Windows UAC process wait error handling (`src/elevate/elevate.hln`, `native/cb_os_win32.c`)**
   - `run_flash_windows()` checks `cb_win_wait_process(hproc, 0) == 1` (`WAIT_OBJECT_0`) to detect worker exit. If `WaitForSingleObject` fails (`WAIT_FAILED`, returning `-1`), the wait loop would continue polling instead of surfacing an error.

## Archive Formats

4. **ZIP central directory signed `I64` addition (`src/compress/zip.hln`)**
   - In `open_file()`, the bounds check `cd_off.to_i64 + cd_size.to_i64 > file_size` uses signed 64-bit arithmetic without explicit overflow guarding on crafted/malformed ZIP64 headers before allocating the central directory buffer.
