/* SPDX-License-Identifier: LGPL-2.1-only */
/* Windows raw disk, IOCTL, UAC elevation, and file dialog wrappers for Cinderboot. */
#ifdef _WIN32
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <winioctl.h>
#include <shellapi.h>
#include <commdlg.h>
#include <shlobj.h>
#include <stdint.h>
#include <stddef.h>
#include <string.h>

static int cb_utf8_to_wide(const char *src, wchar_t *dst, int dst_cap) {
    if (!src || !dst || dst_cap <= 0) return 0;
    return MultiByteToWideChar(CP_UTF8, 0, src, -1, dst, dst_cap);
}

static int64_t cb_wide_to_utf8(const wchar_t *src, uint8_t *dst, size_t cap) {
    if (!src || !dst || cap == 0) return -1;
    int n = WideCharToMultiByte(CP_UTF8, 0, src, -1, (char *)dst, (int)cap, NULL, NULL);
    if (n <= 0) return -(int64_t)GetLastError();
    return (int64_t)(n - 1);
}

int32_t cb_platform_is_windows(void) {
    return 1;
}

int32_t cb_is_elevated(void) {
    return IsUserAnAdmin() ? 1 : 0;
}

int64_t cb_self_executable(uint8_t *buf, size_t cap) {
    wchar_t wpath[4096];
    DWORD len = GetModuleFileNameW(NULL, wpath, 4096);
    if (len == 0 || len >= 4096) return -(int64_t)GetLastError();
    return cb_wide_to_utf8(wpath, buf, cap);
}

/* Linux-only stubs on Windows. */
int64_t cb_open_block_rw_excl(const char *path) { (void)path; return -38; }
int64_t cb_open_block_ro(const char *path) { (void)path; return -38; }
int32_t cb_unmount(const char *target) { (void)target; return -38; }
int32_t cb_errno_is_ebusy(int32_t neg_err) { (void)neg_err; return 0; }
int32_t cb_blk_flush(int64_t fd) { (void)fd; return 0; }
int32_t cb_blk_reread_part(int64_t fd) { (void)fd; return 0; }

uint32_t cb_win_get_logical_drives(void) {
    return (uint32_t)GetLogicalDrives();
}

int64_t cb_win_open_device(const char *path_utf8, int32_t access_mode, int32_t write_through) {
    wchar_t wpath[512];
    if (cb_utf8_to_wide(path_utf8, wpath, 512) <= 0) return -ERROR_INVALID_PARAMETER;
    DWORD access = 0;
    if (access_mode == 1) {
        access = GENERIC_READ;
    } else if (access_mode == 2) {
        access = GENERIC_READ | GENERIC_WRITE;
    }
    DWORD flags = 0;
    if (write_through) {
        flags = FILE_FLAG_WRITE_THROUGH;
    }
    HANDLE h = CreateFileW(
        wpath,
        access,
        FILE_SHARE_READ | FILE_SHARE_WRITE,
        NULL,
        OPEN_EXISTING,
        flags,
        NULL
    );
    if (h == INVALID_HANDLE_VALUE) {
        DWORD e = GetLastError();
        return -((int64_t)(e ? e : 1));
    }
    return (int64_t)(uintptr_t)h;
}

int32_t cb_win_close_handle(int64_t h) {
    if (h <= 0) return 0;
    return CloseHandle((HANDLE)(uintptr_t)h) ? 0 : -(int32_t)GetLastError();
}

int32_t cb_win_device_io_control(
    int64_t h,
    uint32_t code,
    const uint8_t *in_buf,
    uint32_t in_len,
    uint8_t *out_buf,
    uint32_t out_len,
    uint32_t *bytes_ret
) {
    DWORD br = 0;
    BOOL ok = DeviceIoControl(
        (HANDLE)(uintptr_t)h,
        (DWORD)code,
        (LPVOID)in_buf,
        (DWORD)in_len,
        (LPVOID)out_buf,
        (DWORD)out_len,
        &br,
        NULL
    );
    if (bytes_ret) *bytes_ret = (uint32_t)br;
    if (!ok) {
        DWORD e = GetLastError();
        return -((int32_t)(e ? e : 1));
    }
    return 0;
}

int32_t cb_win_find_disk_volumes(uint32_t disk_number, uint8_t *out_buf, size_t cap) {
    if (!out_buf || cap == 0) return 0;
    wchar_t vol[MAX_PATH];
    HANDLE hFind = FindFirstVolumeW(vol, MAX_PATH);
    if (hFind == INVALID_HANDLE_VALUE) return 0;

    size_t used = 0;
    do {
        wchar_t open_path[MAX_PATH];
        size_t wlen = wcslen(vol);
        if (wlen == 0 || wlen >= MAX_PATH) continue;
        memcpy(open_path, vol, (wlen + 1) * sizeof(wchar_t));
        if (open_path[wlen - 1] == L'\\') {
            open_path[wlen - 1] = L'\0';
        }

        HANDLE vh = CreateFileW(
            open_path,
            0,
            FILE_SHARE_READ | FILE_SHARE_WRITE,
            NULL,
            OPEN_EXISTING,
            0,
            NULL
        );
        if (vh == INVALID_HANDLE_VALUE) continue;

        uint8_t ext_buf[4096];
        DWORD br = 0;
        BOOL ok = DeviceIoControl(
            vh,
            IOCTL_VOLUME_GET_VOLUME_DISK_EXTENTS,
            NULL,
            0,
            ext_buf,
            (DWORD)sizeof(ext_buf),
            &br,
            NULL
        );
        CloseHandle(vh);
        if (!ok || br < (DWORD)sizeof(DWORD)) continue;

        const VOLUME_DISK_EXTENTS *vde = (const VOLUME_DISK_EXTENTS *)ext_buf;
        int match = 0;
        for (DWORD i = 0; i < vde->NumberOfDiskExtents; i++) {
            size_t end_off = (size_t)((const uint8_t *)&vde->Extents[i + 1] - ext_buf);
            if (end_off > (size_t)br) break;
            if (vde->Extents[i].DiskNumber == (DWORD)disk_number) {
                match = 1;
                break;
            }
        }
        if (!match) continue;

        char utf8_vol[512];
        int n = WideCharToMultiByte(CP_UTF8, 0, open_path, -1, utf8_vol, (int)sizeof(utf8_vol), NULL, NULL);
        if (n > 1 && used + (size_t)n <= cap) {
            memcpy(out_buf + used, utf8_vol, (size_t)n);
            used += (size_t)n;
        }
    } while (FindNextVolumeW(hFind, vol, MAX_PATH));

    FindVolumeClose(hFind);
    return (int32_t)used;
}

int64_t cb_win_shell_execute_runas(const char *exe_utf8, const char *params_utf8, const char *dir_utf8) {
    wchar_t wexe[4096];
    wchar_t wparams[8192];
    wchar_t wdir[4096];
    if (cb_utf8_to_wide(exe_utf8, wexe, 4096) <= 0) return -ERROR_INVALID_PARAMETER;
    if (cb_utf8_to_wide(params_utf8, wparams, 8192) <= 0) return -ERROR_INVALID_PARAMETER;
    if (cb_utf8_to_wide(dir_utf8, wdir, 4096) <= 0) return -ERROR_INVALID_PARAMETER;

    SHELLEXECUTEINFOW sei;
    ZeroMemory(&sei, sizeof(sei));
    sei.cbSize = sizeof(sei);
    sei.fMask = SEE_MASK_NOCLOSEPROCESS;
    sei.lpVerb = L"runas";
    sei.lpFile = wexe;
    sei.lpParameters = wparams;
    sei.lpDirectory = wdir;
    sei.nShow = SW_HIDE;

    if (!ShellExecuteExW(&sei)) {
        DWORD e = GetLastError();
        return -((int64_t)(e ? e : 1));
    }
    return (int64_t)(uintptr_t)sei.hProcess;
}

int32_t cb_win_wait_process(int64_t hproc, uint32_t timeout_ms) {
    if (hproc <= 0) return -1;
    DWORD res = WaitForSingleObject((HANDLE)(uintptr_t)hproc, (DWORD)timeout_ms);
    if (res == WAIT_OBJECT_0) return 1;
    if (res == WAIT_TIMEOUT) return 0;
    return -1;
}

int32_t cb_win_get_exit_code(int64_t hproc) {
    if (hproc <= 0) return -1;
    DWORD code = 1;
    if (!GetExitCodeProcess((HANDLE)(uintptr_t)hproc, &code)) return -1;
    return (int32_t)code;
}

int32_t cb_win_terminate_process(int64_t hproc, uint32_t code) {
    if (hproc <= 0) return -1;
    return TerminateProcess((HANDLE)(uintptr_t)hproc, (UINT)code) ? 0 : -(int32_t)GetLastError();
}

int64_t cb_win_pick_image_dialog(uint8_t *buf, size_t cap) {
    wchar_t wfile[4096];
    ZeroMemory(wfile, sizeof(wfile));
    static const wchar_t kFilter[] =
        L"Boot Images (*.iso;*.img;*.raw;*.gz;*.bz2;*.zip;*.hlz;*.lz4;*.zst)\0*.iso;*.img;*.raw;*.gz;*.bz2;*.zip;*.hlz;*.lz4;*.zst\0"
        L"All Files (*.*)\0*.*\0\0";

    OPENFILENAMEW ofn;
    ZeroMemory(&ofn, sizeof(ofn));
    ofn.lStructSize = sizeof(ofn);
    ofn.lpstrFilter = kFilter;
    ofn.lpstrFile = wfile;
    ofn.nMaxFile = 4096;
    ofn.lpstrTitle = L"Select Boot Image — Cinderboot";
    ofn.Flags = OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST | OFN_NOCHANGEDIR;

    if (!GetOpenFileNameW(&ofn)) {
        return 0;
    }
    return cb_wide_to_utf8(wfile, buf, cap);
}
#endif
