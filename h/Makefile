# SPDX-License-Identifier: GPL-3.0-only
HLC ?= $(shell command -v hlc 2>/dev/null || echo ../../h-lang/build/bin/hlc)
HLCHECK ?= $(shell command -v hlcheck 2>/dev/null || echo ../../h-lang/build/bin/hlcheck)
HLFMT ?= $(shell command -v hlfmt 2>/dev/null || echo ../../h-lang/build/bin/hlfmt)
CC ?= cc

VERSION ?= 0.0.7
BUILD_DIR := build
DIST_DIR := dist

.PHONY: all check fmt-check test test-formats native-linux build-linux build-windows-obj clean

all: build-linux

$(BUILD_DIR):
	mkdir -p $(BUILD_DIR)

$(DIST_DIR):
	mkdir -p $(DIST_DIR)

$(BUILD_DIR)/cb_os_linux.o: native/cb_os_linux.c | $(BUILD_DIR)
	$(CC) -std=c11 -O2 -Wall -Wextra -c $< -o $@

native-linux: $(BUILD_DIR)/cb_os_linux.o

build-linux: native-linux | $(DIST_DIR)
	$(HLC) build src/main.hl $(BUILD_DIR)/cb_os_linux.o -O2 -o $(DIST_DIR)/cinderboot

build-windows-obj: | $(BUILD_DIR)
	$(HLC) build -c --target x86_64-pc-windows-msvc -O2 src/main.hl -o $(BUILD_DIR)/cinderboot_win64.obj

check:
	$(HLCHECK) src tests

fmt-check:
	$(HLFMT) --check src tests

test-formats:
	$(HLC) test tests/formats_test.hl

test: native-linux
	$(HLC) test tests $(BUILD_DIR)/cb_os_linux.o

clean:
	rm -rf $(BUILD_DIR) $(DIST_DIR)
