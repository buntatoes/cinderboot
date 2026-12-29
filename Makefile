# SPDX-License-Identifier: LGPL-2.1-only
VERSION ?= 0.1.1

HLC ?= $(shell command -v hlc 2>/dev/null || echo ../h-lang/build/bin/hlc)
HLCHECK ?= $(shell command -v hlcheck 2>/dev/null || echo ../h-lang/build/bin/hlcheck)
HLFMT ?= $(shell command -v hlfmt 2>/dev/null || echo ../h-lang/build/bin/hlfmt)
WIN_RUNTIME ?= ../h-lang/build-win/lib/libhl_runtime_win.a
CC ?= cc
MINGW_CC ?= x86_64-w64-mingw32-gcc

BUILD_DIR := build
DIST_DIR := dist

.PHONY: all check fmt-check test native-linux native-windows build-linux build-windows-obj build-windows package package-all clean

all: build-linux

$(BUILD_DIR):
	mkdir -p $(BUILD_DIR)

$(DIST_DIR):
	mkdir -p $(DIST_DIR)

$(BUILD_DIR)/cb_os_linux.o: native/cb_os_linux.c | $(BUILD_DIR)
	$(CC) -std=c11 -O2 -Wall -Wextra -c $< -o $@

$(BUILD_DIR)/cb_os_win32.obj: native/cb_os_win32.c | $(BUILD_DIR)
	$(MINGW_CC) -std=c11 -O2 -Wall -Wextra -c $< -o $@

native-linux: $(BUILD_DIR)/cb_os_linux.o

native-windows: $(BUILD_DIR)/cb_os_win32.obj

check:
	$(HLCHECK) src tests

fmt-check:
	$(HLFMT) --check src tests

test: native-linux
	$(HLC) test tests $(BUILD_DIR)/cb_os_linux.o

build-linux: native-linux | $(DIST_DIR)
	$(HLC) build src/main.hln $(BUILD_DIR)/cb_os_linux.o -O2 -o $(DIST_DIR)/cinderboot

build-windows-obj: | $(BUILD_DIR)
	$(HLC) build -c --target x86_64-pc-windows-msvc -O2 src/main.hln -o $(BUILD_DIR)/cinderboot_win64.obj

build-windows: native-windows | $(DIST_DIR)
	$(HLC) build --target x86_64-pc-windows-gnu --runtime $(WIN_RUNTIME) src/main.hln $(BUILD_DIR)/cb_os_win32.obj -lshell32 -lcomdlg32 -ladvapi32 -O2 -o $(DIST_DIR)/cinderboot-v$(VERSION)-win64.exe

package: build-linux
	rm -rf $(DIST_DIR)/cinderboot-linux-x86_64
	mkdir -p $(DIST_DIR)/cinderboot-linux-x86_64/assets
	cp $(DIST_DIR)/cinderboot $(DIST_DIR)/cinderboot-linux-x86_64/cinderboot
	cp LICENSE NOTICE README.md $(DIST_DIR)/cinderboot-linux-x86_64/
	cp packaging/linux/cinderboot.desktop $(DIST_DIR)/cinderboot-linux-x86_64/
	cp packaging/linux/com.buntatoes.cinderboot.policy $(DIST_DIR)/cinderboot-linux-x86_64/
	cp assets/icon.png assets/icon.svg $(DIST_DIR)/cinderboot-linux-x86_64/assets/
	tar --owner=0 --group=0 --numeric-owner -C $(DIST_DIR) -czf $(DIST_DIR)/cinderboot-linux-x86_64.tar.gz cinderboot-linux-x86_64
	rm -rf $(DIST_DIR)/cinderboot-linux-x86_64

package-all: package build-windows

clean:
	rm -rf $(BUILD_DIR) $(DIST_DIR)
