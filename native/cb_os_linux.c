/* SPDX-License-Identifier: LGPL-2.1-only */
/* Linux block device, mount, and privilege syscall wrappers for Cinderboot. */
#ifdef __linux__
#define _GNU_SOURCE
#include <errno.h>
#include <fcntl.h>
#include <stdint.h>
#include <stddef.h>
#include <sys/ioctl.h>
#include <sys/mount.h>
#include <unistd.h>
#include <linux/fs.h>

int32_t cb_platform_is_windows(void) {
    return 0;
}

int32_t cb_is_elevated(void) {
    return geteuid() == 0 ? 1 : 0;
}

int64_t cb_self_executable(uint8_t *buf, size_t cap) {
    if (!buf || cap == 0) return -EINVAL;
    ssize_t n = readlink("/proc/self/exe", (char *)buf, cap);
    if (n < 0) return -(int64_t)errno;
    return (int64_t)n;
}

int64_t cb_open_block_rw_excl(const char *path) {
    if (!path) return -EINVAL;
    int fd = open(path, O_RDWR | O_EXCL | O_CLOEXEC);
    if (fd < 0) return -(int64_t)errno;
    return (int64_t)fd;
}

int64_t cb_open_block_ro(const char *path) {
    if (!path) return -EINVAL;
    int fd = open(path, O_RDONLY | O_CLOEXEC);
    if (fd < 0) return -(int64_t)errno;
    return (int64_t)fd;
}

int32_t cb_unmount(const char *target) {
    if (!target) return -EINVAL;
    if (umount(target) < 0) return -(int32_t)errno;
    return 0;
}

int32_t cb_errno_is_ebusy(int32_t neg_err) {
    return (neg_err == -EBUSY) ? 1 : 0;
}

int32_t cb_blk_flush(int64_t fd) {
    if (fd < 0) return -EBADF;
    if (ioctl((int)fd, BLKFLSBUF, 0) < 0) return -(int32_t)errno;
    return 0;
}

int32_t cb_blk_reread_part(int64_t fd) {
    if (fd < 0) return -EBADF;
    if (ioctl((int)fd, BLKRRPART, 0) < 0) return -(int32_t)errno;
    return 0;
}

/* Windows-only stubs on Linux so the full H tree compiles and links uniformly. */
uint32_t cb_win_get_logical_drives(void) { return 0; }
int64_t cb_win_open_device(const char *p, int32_t m, int32_t wt) { (void)p; (void)m; (void)wt; return -ENOSYS; }
int32_t cb_win_close_handle(int64_t h) { (void)h; return 0; }
int32_t cb_win_device_io_control(int64_t h, uint32_t c, const uint8_t *ib, uint32_t il, uint8_t *ob, uint32_t ol, uint32_t *br) {
    (void)h; (void)c; (void)ib; (void)il; (void)ob; (void)ol;
    if (br) *br = 0;
    return -ENOSYS;
}
int32_t cb_win_find_disk_volumes(uint32_t disk_number, uint8_t *out_buf, size_t cap) {
    (void)disk_number; (void)out_buf; (void)cap;
    return 0;
}
int64_t cb_win_shell_execute_runas(const char *e, const char *p, const char *d) { (void)e; (void)p; (void)d; return -ENOSYS; }
int32_t cb_win_wait_process(int64_t h, uint32_t ms) { (void)h; (void)ms; return -ENOSYS; }
int32_t cb_win_get_exit_code(int64_t h) { (void)h; return -1; }
int32_t cb_win_terminate_process(int64_t h, uint32_t c) { (void)h; (void)c; return -ENOSYS; }
int64_t cb_win_pick_image_dialog(uint8_t *buf, size_t cap) { (void)buf; (void)cap; return -ENOSYS; }
#endif
