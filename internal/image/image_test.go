// SPDX-License-Identifier: GPL-3.0-only
package image

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenRawStreamCompressed(t *testing.T) {
	payload := bytes.Repeat([]byte("CINDERBOOT-RAW-STREAM-TEST-DATA!"), 4096)
	dir := t.TempDir()

	// 1. Gzip
	gzPath := filepath.Join(dir, "test.img.gz")
	var gzBuf bytes.Buffer
	gw := gzip.NewWriter(&gzBuf)
	_, _ = gw.Write(payload)
	_ = gw.Close()
	if err := os.WriteFile(gzPath, gzBuf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := OpenRawStream(gzPath)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(s.Reader)
	_ = s.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("gzip stream mismatch: got %d bytes, want %d", len(got), len(payload))
	}

	// 2. Zip
	zipPath := filepath.Join(dir, "test.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	w, err := zw.Create("distro.img")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write(payload)
	_ = zw.Close()
	_ = zf.Close()

	s2, err := OpenRawStream(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	got2, err := io.ReadAll(s2.Reader)
	_ = s2.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got2, payload) {
		t.Fatalf("zip stream mismatch: got %d bytes, want %d", len(got2), len(payload))
	}
}

func TestSyntheticUDFWindowsISOInspect(t *testing.T) {
	const totalSectors = 300
	img := make([]byte, totalSectors*udfSectorSize)

	writeTag := func(sec []byte, id uint16) {
		binary.LittleEndian.PutUint16(sec[0:2], id)
	}

	// Sector 256: AVDP pointing MVDS at sector 32 (length 16 sectors)
	avdp := img[256*udfSectorSize : 257*udfSectorSize]
	writeTag(avdp, 2)
	binary.LittleEndian.PutUint32(avdp[16:20], 16*udfSectorSize)
	binary.LittleEndian.PutUint32(avdp[20:24], 32)

	// Sector 32: Partition Descriptor (tag 5) starting at sector 64
	pd := img[32*udfSectorSize : 33*udfSectorSize]
	writeTag(pd, 5)
	binary.LittleEndian.PutUint32(pd[188:192], 64)
	binary.LittleEndian.PutUint32(pd[192:196], 180)

	// Sector 33: Logical Volume Descriptor (tag 6) with FSD at partition LBN 0
	lvd := img[33*udfSectorSize : 34*udfSectorSize]
	writeTag(lvd, 6)
	volName := append([]byte{8}, []byte("WIN11_TEST")...)
	copy(lvd[84:212], volName)
	lvd[211] = byte(len(volName))
	binary.LittleEndian.PutUint32(lvd[212:216], udfSectorSize)
	binary.LittleEndian.PutUint32(lvd[248:252], udfSectorSize)
	binary.LittleEndian.PutUint32(lvd[252:256], 0)

	// Sector 34: Terminating Descriptor (tag 8)
	writeTag(img[34*udfSectorSize:35*udfSectorSize], 8)

	partSec := func(lbn int) []byte {
		off := (64 + lbn) * udfSectorSize
		return img[off : off+udfSectorSize]
	}

	// Partition LBN 0: File Set Descriptor (tag 256), root ICB at LBN 1
	fsd := partSec(0)
	writeTag(fsd, 256)
	binary.LittleEndian.PutUint32(fsd[400:404], udfSectorSize)
	binary.LittleEndian.PutUint32(fsd[404:408], 1)

	makeFID := func(name string, isDir bool, childLBN uint32) []byte {
		encName := append([]byte{8}, []byte(name)...)
		recLen := 38 + len(encName)
		if rem := recLen % 4; rem != 0 {
			recLen += 4 - rem
		}
		b := make([]byte, recLen)
		writeTag(b, 257)
		if isDir {
			b[18] = 0x02
		}
		b[19] = byte(len(encName))
		binary.LittleEndian.PutUint32(b[20:24], udfSectorSize)
		binary.LittleEndian.PutUint32(b[24:28], childLBN)
		copy(b[38:], encName)
		return b
	}

	// Partition LBN 1: Root Directory File Entry
	rootFE := partSec(1)
	rootFIDs := makeFID("sources", true, 2)
	writeTag(rootFE, 261)
	rootFE[27] = 4
	binary.LittleEndian.PutUint16(rootFE[34:36], 3)
	binary.LittleEndian.PutUint64(rootFE[56:64], uint64(len(rootFIDs)))
	binary.LittleEndian.PutUint32(rootFE[172:176], uint32(len(rootFIDs)))
	copy(rootFE[176:], rootFIDs)

	// Partition LBN 2: "sources" Directory File Entry
	srcFE := partSec(2)
	srcFIDs := append(makeFID("boot.wim", false, 3), makeFID("install.wim", false, 4)...)
	writeTag(srcFE, 261)
	srcFE[27] = 4
	binary.LittleEndian.PutUint16(srcFE[34:36], 3)
	binary.LittleEndian.PutUint64(srcFE[56:64], uint64(len(srcFIDs)))
	binary.LittleEndian.PutUint32(srcFE[172:176], uint32(len(srcFIDs)))
	copy(srcFE[176:], srcFIDs)

	// Partition LBN 3: boot.wim
	bootFE := partSec(3)
	bootData := []byte("MSWIM-BOOT-DATA")
	writeTag(bootFE, 261)
	bootFE[27] = 5
	binary.LittleEndian.PutUint16(bootFE[34:36], 3)
	binary.LittleEndian.PutUint64(bootFE[56:64], uint64(len(bootData)))
	binary.LittleEndian.PutUint32(bootFE[172:176], uint32(len(bootData)))
	copy(bootFE[176:], bootData)

	// Partition LBN 4: install.wim (short AD at LBN 5)
	instFE := partSec(4)
	instData := []byte("MSWIM-INSTALL-PAYLOAD")
	writeTag(instFE, 261)
	instFE[27] = 5
	binary.LittleEndian.PutUint16(instFE[34:36], 0)
	binary.LittleEndian.PutUint64(instFE[56:64], uint64(len(instData)))
	binary.LittleEndian.PutUint32(instFE[172:176], 8)
	binary.LittleEndian.PutUint32(instFE[176:180], uint32(len(instData)))
	binary.LittleEndian.PutUint32(instFE[180:184], 5)
	copy(partSec(5), instData)

	isoPath := filepath.Join(t.TempDir(), "win11_synthetic.iso")
	if err := os.WriteFile(isoPath, img, 0o644); err != nil {
		t.Fatal(err)
	}

	info, err := Inspect(isoPath)
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	if info.Kind != KindWindowsISO {
		t.Fatalf("expected KindWindowsISO, got %q", info.Kind)
	}
	if info.VolumeLabel != "WIN11_TEST" {
		t.Fatalf("expected VolumeLabel WIN11_TEST, got %q", info.VolumeLabel)
	}

	f, _ := os.Open(isoPath)
	defer f.Close()
	udf, err := OpenUDF(f, int64(len(img)))
	if err != nil {
		t.Fatal(err)
	}
	rc, sz, err := udf.Open("sources/install.wim")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if sz != uint64(len(instData)) || !bytes.Equal(got, instData) {
		t.Fatalf("install.wim read mismatch: got %q (sz=%d)", got, sz)
	}

	// Verify OpenReaderAt works directly on UDF file extents
	ra, raSize, err := udf.OpenReaderAt("sources/install.wim")
	if err != nil {
		t.Fatal(err)
	}
	part := make([]byte, 7)
	if _, err := ra.ReadAt(part, 6); err != nil {
		t.Fatal(err)
	}
	if raSize != uint64(len(instData)) || string(part) != "INSTALL" {
		t.Fatalf("OpenReaderAt mismatch: got %q", string(part))
	}
}

type memISOFS struct {
	files map[string][]byte
}

func (m memISOFS) Format() string      { return "ISO9660 (Rock Ridge)" }
func (m memISOFS) VolumeLabel() string { return "Pop_OS 22.04 amd64 Nvidia" }
func (m memISOFS) Walk(fn func(Entry) error) error {
	for p, b := range m.files {
		if err := fn(Entry{Path: p, Size: uint64(len(b))}); err != nil {
			return err
		}
	}
	return nil
}
func (m memISOFS) Open(relPath string) (io.ReadCloser, uint64, error) {
	for k, v := range m.files {
		if strings.EqualFold(k, strings.TrimPrefix(relPath, "/")) {
			return io.NopCloser(bytes.NewReader(v)), uint64(len(v)), nil
		}
	}
	return nil, 0, os.ErrNotExist
}
func (m memISOFS) OpenReaderAt(relPath string) (io.ReaderAt, uint64, error) {
	for k, v := range m.files {
		if strings.EqualFold(k, strings.TrimPrefix(relPath, "/")) {
			return bytes.NewReader(v), uint64(len(v)), nil
		}
	}
	return nil, 0, os.ErrNotExist
}

func TestISO9660UUIDPrefersModificationTimestamp(t *testing.T) {
	got := parseISO9660UUID([]byte("2024010100000000"), []byte("2024091518304500"))
	if got != "2024-09-15-18-30-45-00" {
		t.Fatalf("expected modification UUID, got %q", got)
	}
	fallback := parseISO9660UUID([]byte("2024010100000000"), []byte("0000000000000000"))
	if fallback != "2024-01-01-00-00-00-00" {
		t.Fatalf("expected creation fallback UUID, got %q", fallback)
	}
}

func TestDetectPopOSFromEFILoaderAndCustomCasperDir(t *testing.T) {
	casperDir := "casper_pop-os_22.04_amd64_nvidia_debug_42"
	iso := memISOFS{
		files: map[string][]byte{
			casperDir + "/vmlinuz.efi":         []byte("POP-KERNEL"),
			casperDir + "/initrd.gz":           []byte("POP-INITRD"),
			casperDir + "/filesystem.squashfs": []byte("POP-SQUASHFS"),
		},
	}
	// Simulate Pop!_OS loader/entries inside the appended FAT ESP using ESP-relative kernel path.
	efiFiles := map[string][]byte{
		"loader/entries/Pop_OS-recovery.conf": []byte("title Recovery\nlinux /vmlinuz.efi\noptions boot=casper recovery\n"),
		"loader/entries/Pop_OS-current.conf": []byte(
			"title Pop!_OS\n" +
				"linux /EFI/Pop_OS/vmlinuz.efi\n" +
				"initrd /EFI/Pop_OS/initrd.gz\n" +
				"options boot=casper hostname=pop-os username=pop-os noprompt\n" +
				"options modules_load=nvidia nvidia-drm.modeset=1 ---\n",
		),
	}

	prof := DetectLinuxBootWithEFI(iso, efiFiles, "pop-os_22.04_amd64_nvidia_42.iso", "Pop_OS 22.04 amd64 Nvidia", "2024-09-15-18-30-45-00")
	if prof.Family != DistroPopOS {
		t.Fatalf("expected DistroPopOS, got %q", prof.Family)
	}
	if prof.KernelPath != "/"+casperDir+"/vmlinuz.efi" {
		t.Fatalf("expected resolved ISO kernel path, got %q", prof.KernelPath)
	}
	if len(prof.InitrdPaths) != 1 || prof.InitrdPaths[0] != "/"+casperDir+"/initrd.gz" {
		t.Fatalf("expected resolved ISO initrd path, got %v", prof.InitrdPaths)
	}
	args := prof.BuildKernelArgs("11111111-2222-3333-4444-555555555555")
	for _, want := range []string{
		"boot=casper",
		"hostname=pop-os",
		"modules_load=nvidia",
		"live-media-path=/" + casperDir,
		"live-media=/dev/disk/by-partuuid/11111111-2222-3333-4444-555555555555",
	} {
		if !strings.Contains(args, want) {
			t.Fatalf("Pop!_OS kernel args missing %q: %s", want, args)
		}
	}
	if strings.Index(args, "live-media=/dev/disk/by-partuuid/") > strings.Index(args, "---") {
		t.Fatalf("expected live-media= inserted before ---: %s", args)
	}
}

func TestDetectPopOSFromIsolinuxInclude(t *testing.T) {
	casperDir := "casper_pop-os_24.04_amd64_intel_debug_12"
	iso := memISOFS{
		files: map[string][]byte{
			casperDir + "/vmlinuz.efi":         []byte("POP-KERNEL"),
			casperDir + "/initrd.gz":           []byte("POP-INITRD"),
			casperDir + "/filesystem.squashfs": []byte("POP-SQUASHFS"),
			"isolinux/isolinux.cfg":            []byte("default vesamenu.c32\ninclude live.cfg\n"),
			"isolinux/live.cfg": []byte(
				"label live\n" +
					"  menu label Try or Install Pop!_OS\n" +
					"  kernel /" + casperDir + "/vmlinuz.efi\n" +
					"  append initrd=/" + casperDir + "/initrd.gz boot=casper live-media-path=/" + casperDir + " hostname=pop-os username=pop-os noprompt ---\n",
			),
		},
	}

	prof := DetectLinuxBootWithEFI(iso, nil, "pop-os_24.04_amd64_intel_12.iso", "POP_OS", "2025-10-01-12-00-00-00")
	if prof.Family != DistroPopOS {
		t.Fatalf("expected DistroPopOS, got %q", prof.Family)
	}
	if prof.KernelPath != "/"+casperDir+"/vmlinuz.efi" {
		t.Fatalf("unexpected kernel path: %q", prof.KernelPath)
	}
	if len(prof.InitrdPaths) != 1 || prof.InitrdPaths[0] != "/"+casperDir+"/initrd.gz" {
		t.Fatalf("unexpected initrd paths: %v", prof.InitrdPaths)
	}
	args := prof.BuildKernelArgs("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	if strings.Count(args, "live-media-path=") != 1 {
		t.Fatalf("expected single live-media-path=, got: %s", args)
	}
	if !strings.Contains(args, "live-media=/dev/disk/by-partuuid/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee") {
		t.Fatalf("missing PARTUUID live-media pin: %s", args)
	}
}

func TestDetectOmarchyFromLimineConfig(t *testing.T) {
	iso := memISOFS{
		files: map[string][]byte{
			"arch/boot/x86_64/vmlinuz-linux":       []byte("OMARCHY-KERNEL"),
			"arch/boot/intel-ucode.img":            []byte("INTEL-UCODE"),
			"arch/boot/x86_64/initramfs-linux.img": []byte("OMARCHY-INITRD"),
			"boot/limine/limine.conf": []byte(
				"timeout: 5\n" +
					"/UEFI Memtest\n" +
					"    protocol: efi_chainload\n" +
					"    path: boot():/EFI/BOOT/memtest.efi\n" +
					"/Omarchy Fallback\n" +
					"    protocol: linux\n" +
					"    kernel_path: boot():/arch/boot/x86_64/vmlinuz-linux\n" +
					"    kernel_cmdline: archisobasedir=arch fallback\n" +
					"/Omarchy Live\n" +
					"    protocol: linux\n" +
					"    kernel_path: boot():/arch/boot/x86_64/vmlinuz-linux\n" +
					"    module_path: boot():/arch/boot/intel-ucode.img\n" +
					"    module_path: boot():/arch/boot/x86_64/initramfs-linux.img\n" +
					"    kernel_cmdline: archisobasedir=arch archisolabel=OMARCHY_2026 quiet splash\n",
			),
		},
	}

	prof := DetectLinuxBoot(iso, "omarchy-2026.iso", "OMARCHY_2026", "2026-04-01-12-00-00-00")
	if prof.Family != DistroOmarchy {
		t.Fatalf("expected DistroOmarchy, got %q", prof.Family)
	}
	if prof.BadgeLabel() != "OMARCHY" {
		t.Fatalf("expected OMARCHY badge, got %q", prof.BadgeLabel())
	}
	if prof.KernelPath != "/arch/boot/x86_64/vmlinuz-linux" {
		t.Fatalf("unexpected kernel path: %q", prof.KernelPath)
	}
	if len(prof.InitrdPaths) != 2 {
		t.Fatalf("expected 2 initrds from limine.conf, got %v", prof.InitrdPaths)
	}

	uuid := "12345678-90ab-cdef-1234-567890abcdef"
	args := prof.BuildKernelArgs(uuid)
	if !strings.Contains(args, "archisodevice=/dev/disk/by-partuuid/"+uuid) {
		t.Fatalf("missing archisodevice PARTUUID pin: %s", args)
	}
	if strings.Contains(args, "archisolabel=") {
		t.Fatalf("expected archisolabel stripped, got: %s", args)
	}

	safe := prof.BuildSafeGraphicsArgs(uuid)
	if !strings.Contains(safe, "nomodeset") || strings.Contains(safe, "quiet") || strings.Contains(safe, "splash") {
		t.Fatalf("unexpected Safe Graphics args: %s", safe)
	}

	ram, ok := prof.BuildCopyToRAMArgs(uuid)
	if !ok || !strings.Contains(ram, "copytoram=y") {
		t.Fatalf("expected copytoram=y for Omarchy, got ok=%v args=%q", ok, ram)
	}
}

func TestDetectExpandedDistroProfilesAndBadges(t *testing.T) {
	uuid := "aaaaaaaa-1111-2222-3333-bbbbbbbbbbbb"

	cases := []struct {
		name      string
		fileName  string
		label     string
		files     map[string][]byte
		wantFam   DistroFamily
		wantBadge string
		wantRAM   string
	}{
		{
			name:     "NixOS",
			fileName: "nixos-graphical-25.05-x86_64-linux.iso",
			label:    "nixos-graphical-25.05",
			files: map[string][]byte{
				"nix-store.squashfs": []byte("NIX"),
				"boot/bzImage":       []byte("K"),
				"boot/initrd":        []byte("I"),
			},
			wantFam:   DistroNixOS,
			wantBadge: "NIXOS",
			wantRAM:   "copytoram",
		},
		{
			name:     "Alpine",
			fileName: "alpine-extended-3.21-x86_64.iso",
			label:    "alpine-ext 3.21",
			files: map[string][]byte{
				"apks/x86_64/APKINDEX.tar.gz": []byte("A"),
				"boot/vmlinuz-lts":            []byte("K"),
				"boot/initramfs-lts":          []byte("I"),
				"boot/modloop-lts":            []byte("M"),
			},
			wantFam:   DistroAlpine,
			wantBadge: "ALPINE",
			wantRAM:   "",
		},
		{
			name:     "CachyOS",
			fileName: "cachyos-desktop-linux-250101.iso",
			label:    "CACHYOS_2501",
			files: map[string][]byte{
				"arch/boot/x86_64/vmlinuz-linux-cachyos": []byte("K"),
				"arch/boot/x86_64/initramfs-linux.img":   []byte("I"),
			},
			wantFam:   DistroArch,
			wantBadge: "CACHYOS",
			wantRAM:   "copytoram=y",
		},
		{
			name:     "Bazzite",
			fileName: "bazzite-deck-stable-amd64.iso",
			label:    "Bazzite-41",
			files: map[string][]byte{
				"images/pxeboot/vmlinuz":    []byte("K"),
				"images/pxeboot/initrd.img": []byte("I"),
			},
			wantFam:   DistroFedora,
			wantBadge: "BAZZITE",
			wantRAM:   "rd.live.ram=1",
		},
		{
			name:     "SteamOS",
			fileName: "steamdeck-recovery-4.img.iso",
			label:    "STEAMOS_RECOVERY",
			files: map[string][]byte{
				"efi/steamos/grubx64.efi":        []byte("E"),
				"arch/boot/x86_64/vmlinuz-linux": []byte("K"),
			},
			wantFam:   DistroSteamOS,
			wantBadge: "STEAMOS",
			wantRAM:   "copytoram=y",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prof := DetectLinuxBoot(memISOFS{files: tc.files}, tc.fileName, tc.label, "2026-01-01-00-00-00-00")
			if prof.Family != tc.wantFam {
				t.Fatalf("family: got %q, want %q", prof.Family, tc.wantFam)
			}
			if prof.BadgeLabel() != tc.wantBadge {
				t.Fatalf("badge: got %q, want %q", prof.BadgeLabel(), tc.wantBadge)
			}
			if prof.KernelPath == "" {
				t.Fatalf("expected fallback kernel path for %s", tc.name)
			}
			ramArgs, ok := prof.BuildCopyToRAMArgs(uuid)
			if tc.wantRAM == "" {
				if ok {
					t.Fatalf("expected CopyToRAM unsupported for %s, got %q", tc.name, ramArgs)
				}
			} else if !ok || !strings.Contains(ramArgs, tc.wantRAM) {
				t.Fatalf("expected CopyToRAM %q for %s, got ok=%v args=%q", tc.wantRAM, tc.name, ok, ramArgs)
			}
		})
	}
}
