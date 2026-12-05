// SPDX-License-Identifier: GPL-3.0-only
package flash

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/buntatoes/cinderboot/internal/fs"
)

type flakyWriteSeeker struct {
	f          *os.File
	failWrites int
	attempts   int
}

func (w *flakyWriteSeeker) Write(p []byte) (int, error) {
	w.attempts++
	if w.attempts <= w.failWrites {
		return 0, errors.New("simulated transient USB write stall")
	}
	return w.f.Write(p)
}

func (w *flakyWriteSeeker) Seek(offset int64, whence int) (int64, error) {
	return w.f.Seek(offset, whence)
}

func TestWriteRawStreamTransientRecovery(t *testing.T) {
	dir := t.TempDir()
	payload := bytes.Repeat([]byte("RECOVERY-TEST-512B-SECTOR-DATA!!"), 2048) // 64 KiB
	imgPath := filepath.Join(dir, "linux.img")
	if err := os.WriteFile(imgPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}

	usbPath := filepath.Join(dir, "flaky_usb.bin")
	f, err := os.Create(usbPath)
	if err != nil {
		t.Fatal(err)
	}
	flaky := &flakyWriteSeeker{f: f, failWrites: 2}

	var sawRecovering bool
	sum, written, err := WriteRawStream(context.Background(), imgPath, flaky, 1024*1024, 512, func(ev ProgressEvent) {
		if ev.Phase == "recovering" {
			sawRecovering = true
		}
	})
	_ = f.Close()
	if err != nil {
		t.Fatalf("expected transient write error recovery to succeed, got: %v", err)
	}
	if !sawRecovering {
		t.Fatalf("expected recovering progress event during retry")
	}
	if written != uint64(len(payload)) {
		t.Fatalf("expected %d written bytes, got %d", len(payload), written)
	}

	rf, _ := os.Open(usbPath)
	defer rf.Close()
	if err := VerifyRawReadBack(context.Background(), rf, written, sum, nil); err != nil {
		t.Fatalf("read-back verify after recovery failed: %v", err)
	}
}

func TestWriteRawStreamAndVerifyReadBack(t *testing.T) {
	dir := t.TempDir()
	rawPayload := bytes.Repeat([]byte("CINDERBOOT-VERIFY-SECTOR-BLOCK!!"), 2048) // 64 KiB

	gzPath := filepath.Join(dir, "distro.img.gz")
	var gz bytes.Buffer
	gw := gzip.NewWriter(&gz)
	_, _ = gw.Write(rawPayload)
	_ = gw.Close()
	if err := os.WriteFile(gzPath, gz.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	usbPath := filepath.Join(dir, "fake_usb.bin")
	usbFile, err := os.Create(usbPath)
	if err != nil {
		t.Fatal(err)
	}

	sum, written, err := WriteRawStream(context.Background(), gzPath, usbFile, 1024*1024, 512, nil)
	if err != nil {
		t.Fatalf("WriteRawStream failed: %v", err)
	}
	if written != uint64(len(rawPayload)) {
		t.Fatalf("expected %d written bytes, got %d", len(rawPayload), written)
	}
	_ = usbFile.Close()

	// Verify read-back succeeds against written image
	rf, err := os.Open(usbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer rf.Close()
	if err := VerifyRawReadBack(context.Background(), rf, written, sum, nil); err != nil {
		t.Fatalf("VerifyRawReadBack failed: %v", err)
	}

	// Corrupt 1 byte and ensure verification catches it
	data, _ := os.ReadFile(usbPath)
	data[1024] ^= 0xFF
	_ = os.WriteFile(usbPath, data, 0o644)
	rf2, _ := os.Open(usbPath)
	defer rf2.Close()
	if err := VerifyRawReadBack(context.Background(), rf2, written, sum, nil); err == nil {
		t.Fatalf("expected SHA-256 verification failure on corrupted disk")
	}
}

func TestWriteRawStreamCancellation(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "big.img")
	payload := bytes.Repeat([]byte("CANCEL-TEST-DATA"), 256*1024) // 4 MiB
	if err := os.WriteFile(imgPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	usbPath := filepath.Join(dir, "usb.bin")
	f, err := os.Create(usbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err = WriteRawStream(ctx, imgPath, f, 16*1024*1024, 512, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}
}

func TestWriteMultibootEndToEnd(t *testing.T) {
	dir := t.TempDir()

	ubuntuISO := filepath.Join(dir, "ubuntu-24.04-desktop-amd64.iso")
	voidISO := filepath.Join(dir, "void-live-x86_64.iso")

	// Build a synthetic Ubuntu ISO9660 with embedded GPT FAT32 EFI System Partition (BOOTX64.EFI + grubx64.efi).
	buildSyntheticLinuxISO(t, ubuntuISO, "UBUNTU 24_04", "2024082716232600", map[string][]byte{
		"casper/vmlinuz":      []byte("UBUNTU-KERNEL"),
		"casper/initrd":       []byte("UBUNTU-INITRD"),
		"boot/grub/grub.cfg":  []byte("menuentry \"Try or Install Ubuntu\" {\n  linux /casper/vmlinuz quiet splash ---\n  initrd /casper/initrd\n}\n"),
	}, true)

	// Build a synthetic Void Linux ISO9660.
	buildSyntheticLinuxISO(t, voidISO, "VOID_LIVE", "2024031412000000", map[string][]byte{
		"boot/vmlinuz": []byte("VOID-KERNEL"),
		"boot/initrd":  []byte("VOID-INITRD"),
	}, false)

	// Create a 192 MiB virtual USB disk (64 MiB ESP + two ~40 MiB+ ISOs).
	const diskSize uint64 = 192 * 1024 * 1024
	usbPath := filepath.Join(dir, "multiboot_usb.img")
	usbFile, err := os.Create(usbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer usbFile.Close()
	if err := usbFile.Truncate(int64(diskSize)); err != nil {
		t.Fatal(err)
	}

	spec := JobSpec{
		ImagePaths: []string{ubuntuISO, voidISO},
		Mode:       ModeMultiboot,
	}
	if err := WriteMultiboot(context.Background(), spec, usbFile, diskSize, 512, nil); err != nil {
		t.Fatalf("WriteMultiboot failed: %v", err)
	}

	// Verify GPT contains 3 partitions: ESP + Ubuntu + Void.
	parts, err := fs.ParseGPTPartitions(usbFile, int64(diskSize), 512)
	if err != nil {
		t.Fatalf("ParseGPTPartitions failed: %v", err)
	}
	if len(parts) != 3 {
		t.Fatalf("expected 3 GPT partitions (ESP + 2 ISOs), got %d", len(parts))
	}
	if parts[0].TypeGUID != fs.GPTTypeEFI {
		t.Fatalf("partition 1 must have GPTTypeEFI")
	}

	// Read back Partition 1 (FAT32 ESP) using our pure-Go FATReader.
	espOff := int64(parts[0].FirstLBA * 512)
	espLen := int64((parts[0].LastLBA - parts[0].FirstLBA + 1) * 512)
	fr, err := fs.OpenFATReader(io.NewSectionReader(usbFile, espOff, espLen), espLen)
	if err != nil {
		t.Fatalf("OpenFATReader on multiboot ESP failed: %v", err)
	}
	espFiles, err := fr.ReadAllFiles(16 * 1024 * 1024)
	if err != nil {
		t.Fatalf("ReadAllFiles on ESP failed: %v", err)
	}
	lowerFiles := make(map[string][]byte)
	for k, v := range espFiles {
		lowerFiles[strings.ToLower(k)] = v
	}

	for _, req := range []string{
		"efi/boot/bootx64.efi",
		"efi/boot/grubx64.efi",
		"efi/boot/grub.cfg",
		"efi/ubuntu/grub.cfg",
		"efi/fedora/grub.cfg",
		"boot/grub/grub.cfg",
		".disk/info",
	} {
		if _, ok := lowerFiles[req]; !ok {
			t.Fatalf("missing required multiboot ESP file %q (have: %v)", req, espFiles)
		}
	}

	menu := string(lowerFiles["boot/grub/grub.cfg"])
	ubuntuUUID := fs.FormatGUID(parts[1].UniqueGUID)
	voidUUID := fs.FormatGUID(parts[2].UniqueGUID)
	if !strings.Contains(menu, "2024-08-27-16-23-26-00") || !strings.Contains(menu, "live-media=/dev/disk/by-partuuid/"+ubuntuUUID) {
		t.Fatalf("generated grub.cfg missing Ubuntu PARTUUID entry:\n%s", menu)
	}
	if !strings.Contains(menu, "2024-03-14-12-00-00-00") || !strings.Contains(menu, "root=live:PARTUUID="+voidUUID) {
		t.Fatalf("generated grub.cfg missing Void PARTUUID entry:\n%s", menu)
	}
	if !strings.Contains(menu, "Native UEFI Chainload") {
		t.Fatalf("generated grub.cfg missing UEFI chainload submenu:\n%s", menu)
	}

	// Verify raw ISO bytes written to Partition 2 & 3 match source files.
	wantVoid, _ := os.ReadFile(voidISO)
	gotVoid := make([]byte, len(wantVoid))
	if _, err := usbFile.ReadAt(gotVoid, int64(parts[2].FirstLBA*512)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotVoid, wantVoid) {
		t.Fatalf("Partition 3 raw Void ISO bytes mismatch")
	}
}

func TestWriteMultibootWithPopOSRockRidge(t *testing.T) {
	dir := t.TempDir()

	ubuntuISO := filepath.Join(dir, "ubuntu-24.04-desktop-amd64.iso")
	popISO := filepath.Join(dir, "pop-os_22.04_amd64_nvidia_42.iso")
	casperDir := "casper_pop-os_22.04_amd64_nvidia_debug_42"

	buildSyntheticLinuxISO(t, ubuntuISO, "UBUNTU 24_04", "2024082716232600", map[string][]byte{
		"casper/vmlinuz":     []byte("UBUNTU-KERNEL"),
		"casper/initrd":      []byte("UBUNTU-INITRD"),
		"boot/grub/grub.cfg": []byte("menuentry \"Try or Install Ubuntu\" {\n  linux /casper/vmlinuz quiet splash ---\n  initrd /casper/initrd\n}\n"),
	}, true)

	// Build a Pop!_OS-style ISO using Rock Ridge NM records (truncated uppercase ISO names + full POSIX Rock Ridge names),
	// distinct modification timestamp (which GRUB2 uses as ISO9660 UUID), and an appended systemd-boot FAT ESP with loader/entries.
	buildSyntheticRockRidgePopISO(t, popISO, "Pop_OS 22.04", "2024010100000000", "2024111509300000", map[string][]byte{
		casperDir + "/vmlinuz.efi":         []byte("POP-KERNEL"),
		casperDir + "/initrd.gz":           []byte("POP-INITRD"),
		casperDir + "/filesystem.squashfs": []byte("POP-SQUASHFS"),
	}, map[string][]byte{
		"EFI/BOOT/BOOTX64.EFI": []byte("MZ-SYSTEMD-BOOT"),
		"loader/entries/Pop_OS-current.conf": []byte(
			"title Pop!_OS\n" +
				"linux /EFI/Pop_OS/vmlinuz.efi\n" +
				"initrd /EFI/Pop_OS/initrd.gz\n" +
				"options boot=casper hostname=pop-os username=pop-os noprompt modules_load=nvidia nvidia-drm.modeset=1 ---\n",
		),
	})

	const diskSize uint64 = 192 * 1024 * 1024
	usbPath := filepath.Join(dir, "multiboot_pop_usb.img")
	usbFile, err := os.Create(usbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer usbFile.Close()
	if err := usbFile.Truncate(int64(diskSize)); err != nil {
		t.Fatal(err)
	}

	spec := JobSpec{
		ImagePaths: []string{ubuntuISO, popISO},
		Mode:       ModeMultiboot,
	}
	if err := WriteMultiboot(context.Background(), spec, usbFile, diskSize, 512, nil); err != nil {
		t.Fatalf("WriteMultiboot with Pop!_OS failed: %v", err)
	}

	parts, err := fs.ParseGPTPartitions(usbFile, int64(diskSize), 512)
	if err != nil || len(parts) != 3 {
		t.Fatalf("expected 3 GPT partitions, got %d (err=%v)", len(parts), err)
	}

	espOff := int64(parts[0].FirstLBA * 512)
	espLen := int64((parts[0].LastLBA - parts[0].FirstLBA + 1) * 512)
	fr, err := fs.OpenFATReader(io.NewSectionReader(usbFile, espOff, espLen), espLen)
	if err != nil {
		t.Fatalf("OpenFATReader failed: %v", err)
	}
	espFiles, err := fr.ReadAllFiles(16 * 1024 * 1024)
	if err != nil {
		t.Fatalf("ReadAllFiles failed: %v", err)
	}
	var menu string
	for k, v := range espFiles {
		if strings.EqualFold(k, "boot/grub/grub.cfg") {
			menu = string(v)
			break
		}
	}

	popUUID := fs.FormatGUID(parts[2].UniqueGUID)
	for _, want := range []string{
		"(POP-OS)",
		"2024-11-15-09-30-00-00",
		"linux /" + casperDir + "/vmlinuz.efi",
		"initrd /" + casperDir + "/initrd.gz",
		"live-media-path=/" + casperDir,
		"live-media=/dev/disk/by-partuuid/" + popUUID,
		"modules_load=nvidia",
	} {
		if !strings.Contains(menu, want) {
			t.Fatalf("generated grub.cfg missing Pop!_OS directive %q:\n%s", want, menu)
		}
	}
}

func buildSyntheticRockRidgePopISO(t *testing.T, outPath, label, createdTS, modifiedTS string, isoFiles, espFiles map[string][]byte) {
	t.Helper()
	const isoSec = 2048
	isoBytes := uint64(40 * 1024 * 1024)
	f, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(int64(isoBytes)); err != nil {
		t.Fatal(err)
	}

	type dirNode struct {
		dirs  map[string]*dirNode
		files map[string][]byte
		lba   uint32
		size  uint32
	}
	root := &dirNode{dirs: map[string]*dirNode{}, files: map[string][]byte{}}
	for rel, content := range isoFiles {
		parts := strings.Split(rel, "/")
		cur := root
		for _, seg := range parts[:len(parts)-1] {
			if cur.dirs[seg] == nil {
				cur.dirs[seg] = &dirNode{dirs: map[string]*dirNode{}, files: map[string][]byte{}}
			}
			cur = cur.dirs[seg]
		}
		cur.files[parts[len(parts)-1]] = content
	}

	makeShortISO := func(name string, isDir bool) string {
		up := strings.ToUpper(name)
		if len(up) > 8 {
			up = up[:8]
		}
		if !isDir {
			return up + ";1"
		}
		return up
	}

	nextLBA := uint32(20)
	var writeNode func(n *dirNode)
	writeNode = func(n *dirNode) {
		for _, sub := range n.dirs {
			writeNode(sub)
		}
		var dirBuf bytes.Buffer
		appendRRRec := func(fullName string, lba, size uint32, isDir bool) {
			short := makeShortISO(fullName, isDir)
			// Build Rock Ridge NM entry: 'N','M', len, version=1, flags=0, fullName...
			nm := make([]byte, 5+len(fullName))
			nm[0], nm[1] = 'N', 'M'
			nm[2] = byte(len(nm))
			nm[3] = 1
			nm[4] = 0
			copy(nm[5:], fullName)

			baseLen := 33 + len(short)
			if baseLen%2 != 0 {
				baseLen++
			}
			recLen := baseLen + len(nm)
			if recLen%2 != 0 {
				recLen++
			}
			rec := make([]byte, recLen)
			rec[0] = byte(recLen)
			binary.LittleEndian.PutUint32(rec[2:6], lba)
			binary.LittleEndian.PutUint32(rec[10:14], size)
			if isDir {
				rec[25] = 0x02
			}
			rec[32] = byte(len(short))
			copy(rec[33:], short)
			copy(rec[baseLen:], nm)
			dirBuf.Write(rec)
		}
		for name, sub := range n.dirs {
			appendRRRec(name, sub.lba, sub.size, true)
		}
		for name, data := range n.files {
			flba := nextLBA
			secs := uint32((len(data) + isoSec - 1) / isoSec)
			if secs == 0 {
				secs = 1
			}
			nextLBA += secs
			if _, err := f.WriteAt(data, int64(flba)*isoSec); err != nil {
				t.Fatal(err)
			}
			appendRRRec(name, flba, uint32(len(data)), false)
		}
		n.lba = nextLBA
		raw := dirBuf.Bytes()
		if len(raw) == 0 {
			raw = make([]byte, isoSec)
		}
		secs := uint32((len(raw) + isoSec - 1) / isoSec)
		n.size = secs * isoSec
		nextLBA += secs
		padded := make([]byte, n.size)
		copy(padded, raw)
		if _, err := f.WriteAt(padded, int64(n.lba)*isoSec); err != nil {
			t.Fatal(err)
		}
	}
	writeNode(root)

	pvd := make([]byte, isoSec)
	pvd[0] = 1
	copy(pvd[1:6], "CD001")
	pvd[6] = 1
	copy(pvd[40:72], strings.Repeat(" ", 32))
	copy(pvd[40:72], label)
	binary.LittleEndian.PutUint32(pvd[158:162], root.lba)
	binary.LittleEndian.PutUint32(pvd[166:170], root.size)
	copy(pvd[813:829], createdTS)
	copy(pvd[830:846], modifiedTS)
	if _, err := f.WriteAt(pvd, 16*isoSec); err != nil {
		t.Fatal(err)
	}
	term := make([]byte, isoSec)
	term[0] = 255
	copy(term[1:6], "CD001")
	term[6] = 1
	if _, err := f.WriteAt(term, 17*isoSec); err != nil {
		t.Fatal(err)
	}

	espOff := uint64(2 * 1024 * 1024)
	espSize := uint64(36 * 1024 * 1024)
	gptParts := []fs.GPTPartition{
		{
			TypeGUID:   fs.GPTTypeBasicData,
			UniqueGUID: fs.NewRandomGUID(),
			FirstLBA:   64,
			LastLBA:    (espOff / 512) - 1,
			Name:       "ISO9660",
		},
		{
			TypeGUID:   fs.GPTTypeEFI,
			UniqueGUID: fs.NewRandomGUID(),
			FirstLBA:   espOff / 512,
			LastLBA:    (espOff+espSize)/512 - 1,
			Name:       "PopESP",
		},
	}
	if err := fs.WriteGPT(f, isoBytes, 512, gptParts); err != nil {
		t.Fatal(err)
	}
	fw, err := fs.FormatFAT32(f, int64(espOff), espSize, 512, "POP_ESP")
	if err != nil {
		t.Fatal(err)
	}
	for rel, content := range espFiles {
		if err := fw.WriteBytes(rel, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := fw.Close(); err != nil {
		t.Fatal(err)
	}
}

// buildSyntheticLinuxISO creates a valid ISO9660 image with optional embedded GPT FAT32 ESP for testing.
func buildSyntheticLinuxISO(t *testing.T, outPath, label, ts16 string, files map[string][]byte, withGPTEFI bool) {
	t.Helper()
	const isoSec = 2048

	// Minimal ISO9660 size; if withGPTEFI, include a 36 MiB FAT32 ESP partition appended inside the ISO.
	isoBytes := uint64(2 * 1024 * 1024)
	if withGPTEFI {
		isoBytes = 40 * 1024 * 1024
	}
	f, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(int64(isoBytes)); err != nil {
		t.Fatal(err)
	}

	// Build flat ISO9660 tree (supports nested directories via simple recursion).
	type dirNode struct {
		dirs  map[string]*dirNode
		files map[string][]byte
		lba   uint32
		size  uint32
	}
	root := &dirNode{dirs: map[string]*dirNode{}, files: map[string][]byte{}}
	for rel, content := range files {
		parts := strings.Split(rel, "/")
		cur := root
		for _, seg := range parts[:len(parts)-1] {
			if cur.dirs[seg] == nil {
				cur.dirs[seg] = &dirNode{dirs: map[string]*dirNode{}, files: map[string][]byte{}}
			}
			cur = cur.dirs[seg]
		}
		cur.files[parts[len(parts)-1]] = content
	}

	nextLBA := uint32(20)
	var writeNode func(n *dirNode)
	writeNode = func(n *dirNode) {
		for _, sub := range n.dirs {
			writeNode(sub)
		}
		var dirBuf bytes.Buffer
		appendRec := func(name string, lba, size uint32, isDir bool) {
			recLen := 33 + len(name)
			if recLen%2 != 0 {
				recLen++
			}
			rec := make([]byte, recLen)
			rec[0] = byte(recLen)
			binary.LittleEndian.PutUint32(rec[2:6], lba)
			binary.LittleEndian.PutUint32(rec[10:14], size)
			if isDir {
				rec[25] = 0x02
			}
			rec[32] = byte(len(name))
			copy(rec[33:], name)
			dirBuf.Write(rec)
		}
		for name, sub := range n.dirs {
			appendRec(name, sub.lba, sub.size, true)
		}
		for name, data := range n.files {
			flba := nextLBA
			secs := uint32((len(data) + isoSec - 1) / isoSec)
			if secs == 0 {
				secs = 1
			}
			nextLBA += secs
			if _, err := f.WriteAt(data, int64(flba)*isoSec); err != nil {
				t.Fatal(err)
			}
			appendRec(name+";1", flba, uint32(len(data)), false)
		}
		n.lba = nextLBA
		raw := dirBuf.Bytes()
		if len(raw) == 0 {
			raw = make([]byte, isoSec)
		}
		secs := uint32((len(raw) + isoSec - 1) / isoSec)
		n.size = secs * isoSec
		nextLBA += secs
		padded := make([]byte, n.size)
		copy(padded, raw)
		if _, err := f.WriteAt(padded, int64(n.lba)*isoSec); err != nil {
			t.Fatal(err)
		}
	}
	writeNode(root)

	// Write ISO9660 Primary Volume Descriptor at sector 16 & Terminator at sector 17.
	pvd := make([]byte, isoSec)
	pvd[0] = 1
	copy(pvd[1:6], "CD001")
	pvd[6] = 1
	copy(pvd[40:72], strings.Repeat(" ", 32))
	copy(pvd[40:72], label)
	binary.LittleEndian.PutUint32(pvd[158:162], root.lba)
	binary.LittleEndian.PutUint32(pvd[166:170], root.size)
	copy(pvd[813:829], ts16)
	if _, err := f.WriteAt(pvd, 16*isoSec); err != nil {
		t.Fatal(err)
	}
	term := make([]byte, isoSec)
	term[0] = 255
	copy(term[1:6], "CD001")
	term[6] = 1
	if _, err := f.WriteAt(term, 17*isoSec); err != nil {
		t.Fatal(err)
	}

	if withGPTEFI {
		// Append a 36 MiB FAT32 ESP starting at 2 MiB inside the synthetic ISO and write a valid GPT header.
		espOff := uint64(2 * 1024 * 1024)
		espSize := uint64(36 * 1024 * 1024)
		gptParts := []fs.GPTPartition{
			{
				TypeGUID:   fs.GPTTypeBasicData,
				UniqueGUID: fs.NewRandomGUID(),
				FirstLBA:   64,
				LastLBA:    (espOff / 512) - 1,
				Name:       "ISO9660",
			},
			{
				TypeGUID:   fs.GPTTypeEFI,
				UniqueGUID: fs.NewRandomGUID(),
				FirstLBA:   espOff / 512,
				LastLBA:    (espOff+espSize)/512 - 1,
				Name:       "Appended2",
			},
		}
		if err := fs.WriteGPT(f, isoBytes, 512, gptParts); err != nil {
			t.Fatal(err)
		}
		fw, err := fs.FormatFAT32(f, int64(espOff), espSize, 512, "UBUNTU_ESP")
		if err != nil {
			t.Fatal(err)
		}
		if err := fw.WriteBytes("EFI/BOOT/BOOTX64.EFI", []byte("MZ-SHIM-SIGNED-EFI")); err != nil {
			t.Fatal(err)
		}
		if err := fw.WriteBytes("EFI/BOOT/grubx64.efi", []byte("MZ-GRUB2-SIGNED-EFI")); err != nil {
			t.Fatal(err)
		}
		if err := fw.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWriteMultibootThemeExtraBootAndSharedDataPartition(t *testing.T) {
	dir := t.TempDir()

	ubuntuISO := filepath.Join(dir, "ubuntu-24.04-desktop-amd64.iso")
	omarchyISO := filepath.Join(dir, "omarchy-2026.iso")

	buildSyntheticLinuxISO(t, ubuntuISO, "UBUNTU 24_04", "2024082716232600", map[string][]byte{
		"casper/vmlinuz":             []byte("UBUNTU-KERNEL"),
		"casper/initrd":              []byte("UBUNTU-INITRD"),
		"boot/grub/fonts/unicode.pf2": []byte("FILE\x00\x00\x00\x04PFF2FAKE-FONT-DATA"),
		"boot/grub/grub.cfg":         []byte("menuentry \"Try Ubuntu\" {\n  linux /casper/vmlinuz quiet splash ---\n  initrd /casper/initrd\n}\n"),
	}, true)

	buildSyntheticLinuxISO(t, omarchyISO, "OMARCHY_2026", "2026040112000000", map[string][]byte{
		"arch/boot/x86_64/vmlinuz-linux":       []byte("OMARCHY-KERNEL"),
		"arch/boot/x86_64/initramfs-linux.img": []byte("OMARCHY-INITRD"),
		"boot/limine/limine.conf": []byte(
			"/Omarchy\n" +
				"  kernel_path: boot():/arch/boot/x86_64/vmlinuz-linux\n" +
				"  module_path: boot():/arch/boot/x86_64/initramfs-linux.img\n" +
				"  kernel_cmdline: archisobasedir=arch quiet splash\n",
		),
	}, false)

	// 256 MiB virtual USB: 64 MiB ESP + 40 MiB Ubuntu + 2 MiB Omarchy -> ~149 MiB leftover for MYDATA FAT32.
	const diskSize uint64 = 256 * 1024 * 1024
	usbPath := filepath.Join(dir, "multiboot_data_usb.img")
	usbFile, err := os.Create(usbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer usbFile.Close()
	if err := usbFile.Truncate(int64(diskSize)); err != nil {
		t.Fatal(err)
	}

	spec := JobSpec{
		ImagePaths: []string{ubuntuISO, omarchyISO},
		Mode:       ModeMultiboot,
		Multiboot: MultibootOptions{
			MenuTheme:      "omarchy",
			TimeoutSeconds: 15,
			CreateDataPart: true,
			DataPartLabel:  "MYDATA",
		},
	}
	if err := WriteMultiboot(context.Background(), spec, usbFile, diskSize, 512, nil); err != nil {
		t.Fatalf("WriteMultiboot with theme + data partition failed: %v", err)
	}

	parts, err := fs.ParseGPTPartitions(usbFile, int64(diskSize), 512)
	if err != nil {
		t.Fatalf("ParseGPTPartitions failed: %v", err)
	}
	if len(parts) != 4 {
		t.Fatalf("expected 4 GPT partitions (ESP + 2 ISOs + MYDATA), got %d", len(parts))
	}
	if parts[3].Name != "MYDATA" || parts[3].TypeGUID != fs.GPTTypeBasicData {
		t.Fatalf("unexpected shared data partition metadata: name=%q", parts[3].Name)
	}

	// Verify Partition 4 is a valid readable FAT32 filesystem.
	dataOff := int64(parts[3].FirstLBA * 512)
	dataLen := int64((parts[3].LastLBA - parts[3].FirstLBA + 1) * 512)
	dfr, err := fs.OpenFATReader(io.NewSectionReader(usbFile, dataOff, dataLen), dataLen)
	if err != nil {
		t.Fatalf("shared data partition is not valid FAT32: %v", err)
	}
	if _, err := dfr.ReadAllFiles(1024 * 1024); err != nil {
		t.Fatalf("failed reading shared FAT32 data partition: %v", err)
	}

	// Verify styled GRUB2 menu directives, Omarchy entry, Boot Options submenu, and Power Off.
	espOff := int64(parts[0].FirstLBA * 512)
	espLen := int64((parts[0].LastLBA - parts[0].FirstLBA + 1) * 512)
	fr, err := fs.OpenFATReader(io.NewSectionReader(usbFile, espOff, espLen), espLen)
	if err != nil {
		t.Fatalf("OpenFATReader on ESP failed: %v", err)
	}
	espFiles, err := fr.ReadAllFiles(16 * 1024 * 1024)
	if err != nil {
		t.Fatalf("ReadAllFiles on ESP failed: %v", err)
	}
	lowerESP := make(map[string][]byte, len(espFiles))
	for k, v := range espFiles {
		lowerESP[strings.ToLower(k)] = v
	}
	menu := string(lowerESP["boot/grub/grub.cfg"])
	for _, reqAsset := range []string{
		"boot/grub/fonts/unicode.pf2",
		"boot/grub/themes/cinderboot/theme.txt",
		"boot/grub/themes/cinderboot/background.png",
		"boot/grub/themes/cinderboot/menu_c.png",
		"boot/grub/themes/cinderboot/select_w.png",
	} {
		if len(lowerESP[reqAsset]) == 0 {
			t.Fatalf("missing graphical GRUB theme asset %q on ESP", reqAsset)
		}
	}
	bgCfg, err := png.DecodeConfig(bytes.NewReader(lowerESP["boot/grub/themes/cinderboot/background.png"]))
	if err != nil || bgCfg.Width != 1280 || bgCfg.Height != 720 {
		t.Fatalf("expected valid 1280x720 background.png on ESP, got %dx%d err=%v", bgCfg.Width, bgCfg.Height, err)
	}
	for _, want := range []string{
		"set pager=0",
		"set timeout=15",
		"set menu_color_highlight=black/cyan",
		"search --no-floppy --fs-uuid --set=cinder_esp",
		"if loadfont ($cinder_esp)/boot/grub/fonts/unicode.pf2; then",
		"if insmod gfxterm; then",
		"terminal_output gfxterm",
		"if insmod png; then",
		"if insmod gfxmenu; then",
		"set theme=($cinder_esp)/boot/grub/themes/cinderboot/theme.txt",
		"(OMARCHY)",
		"Boot Options (Safe Graphics / Copy to RAM)",
		"Safe Graphics (nomodeset)",
		"Copy to RAM",
		"copytoram=y",
		"toram",
		"Power Off",
		"halt",
	} {
		if !strings.Contains(menu, want) {
			t.Fatalf("generated grub.cfg missing %q:\n%s", want, menu)
		}
	}
}

func TestBuildGrubThemeAssetsValidPNGs(t *testing.T) {
	for _, name := range []string{"cinder", "omarchy", "nord", "catppuccin", "gruvbox", "classic"} {
		theme := ResolveMultibootTheme(name)
		assets, err := buildGrubThemeAssets(theme, 20)
		if err != nil {
			t.Fatalf("buildGrubThemeAssets(%q) failed: %v", name, err)
		}
		if !strings.Contains(assets.ThemeTxt, `desktop-image: "background.png"`) ||
			!strings.Contains(assets.ThemeTxt, `scrollbar_thumb = "select_*.png"`) ||
			!strings.Contains(assets.ThemeTxt, `id = "__timeout__"`) {
			t.Fatalf("unexpected theme.txt for %q:\n%s", name, assets.ThemeTxt)
		}
		// Keep theme.txt strictly printable ASCII so stripped .pf2 fonts never render missing-glyph boxes.
		for i := 0; i < len(assets.ThemeTxt); i++ {
			if assets.ThemeTxt[i] > 127 {
				t.Fatalf("theme.txt for %q contains non-ASCII byte 0x%02x", name, assets.ThemeTxt[i])
			}
		}
		if len(assets.Files) != 19 { // 1 background + 9 menu slices + 9 select slices
			t.Fatalf("expected 19 PNG assets for %q, got %d", name, len(assets.Files))
		}
		for fname, data := range assets.Files {
			cfg, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("asset %s for theme %q is not valid PNG: %v", fname, name, err)
			}
			if fname == "background.png" && (cfg.Width != 1280 || cfg.Height != 720) {
				t.Fatalf("expected 1280x720 background for %q, got %dx%d", name, cfg.Width, cfg.Height)
			}
		}

		noTimeout, err := buildGrubThemeAssets(theme, -1)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(noTimeout.ThemeTxt, `id = "__timeout__"`) {
			t.Fatalf("expected progress bar omitted when timeout=-1 for %q", name)
		}
	}
}

func TestWriteMultibootSkipsDataPartitionWhenSpaceSmallAndRespectsDisableExtraBoot(t *testing.T) {
	dir := t.TempDir()
	ubuntuISO := filepath.Join(dir, "ubuntu-24.04-desktop-amd64.iso")
	buildSyntheticLinuxISO(t, ubuntuISO, "UBUNTU 24_04", "2024082716232600", map[string][]byte{
		"casper/vmlinuz":     []byte("UBUNTU-KERNEL"),
		"casper/initrd":      []byte("UBUNTU-INITRD"),
		"boot/grub/grub.cfg": []byte("menuentry \"Ubuntu\" {\n  linux /casper/vmlinuz quiet splash ---\n  initrd /casper/initrd\n}\n"),
	}, true)

	// 120 MiB disk: 64 MiB ESP + 40 MiB ISO leaves ~15 MiB (< 64 MiB threshold) -> data partition skipped cleanly.
	const diskSize uint64 = 120 * 1024 * 1024
	usbPath := filepath.Join(dir, "small_multiboot.img")
	usbFile, err := os.Create(usbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer usbFile.Close()
	if err := usbFile.Truncate(int64(diskSize)); err != nil {
		t.Fatal(err)
	}

	var sawSkipMsg bool
	spec := JobSpec{
		ImagePaths: []string{ubuntuISO},
		Mode:       ModeMultiboot,
		Multiboot: MultibootOptions{
			MenuTheme:        "gruvbox",
			TimeoutSeconds:   -1,
			CreateDataPart:   true,
			DisableExtraBoot: true,
		},
	}
	err = WriteMultiboot(context.Background(), spec, usbFile, diskSize, 512, func(ev ProgressEvent) {
		if strings.Contains(ev.Message, "Skipping shared data partition") {
			sawSkipMsg = true
		}
	})
	if err != nil {
		t.Fatalf("WriteMultiboot failed: %v", err)
	}
	if !sawSkipMsg {
		t.Fatalf("expected skip notice when remaining space < 64 MiB")
	}

	parts, err := fs.ParseGPTPartitions(usbFile, int64(diskSize), 512)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 2 {
		t.Fatalf("expected 2 partitions (ESP + ISO, no data part), got %d", len(parts))
	}

	espOff := int64(parts[0].FirstLBA * 512)
	espLen := int64((parts[0].LastLBA - parts[0].FirstLBA + 1) * 512)
	fr, err := fs.OpenFATReader(io.NewSectionReader(usbFile, espOff, espLen), espLen)
	if err != nil {
		t.Fatal(err)
	}
	espFiles, err := fr.ReadAllFiles(16 * 1024 * 1024)
	if err != nil {
		t.Fatal(err)
	}
	var menu string
	for k, v := range espFiles {
		if strings.EqualFold(k, "boot/grub/grub.cfg") {
			menu = string(v)
		}
	}
	if !strings.Contains(menu, "set timeout=-1") || !strings.Contains(menu, "set menu_color_highlight=black/brown") {
		t.Fatalf("expected timeout=-1 and gruvbox highlight in grub.cfg:\n%s", menu)
	}
	if strings.Contains(menu, "Boot Options (Safe Graphics / Copy to RAM)") {
		t.Fatalf("expected Boot Options submenu omitted when DisableExtraBoot=true:\n%s", menu)
	}
}
