// SPDX-License-Identifier: GPL-3.0-only
package unattend

import (
	"strings"
	"testing"
)

func TestGenerateAutoUnattend(t *testing.T) {
	if out, err := Generate(Options{}); err != nil || out != nil {
		t.Fatalf("expected nil output when disabled, got len=%d err=%v", len(out), err)
	}

	xmlBytes, err := Generate(Options{
		BypassRequirements: true,
		BypassMSA:          true,
		DisableBitLocker:   true,
		SkipPrivacy:        true,
		LocalUsername:      "AdminUser",
	})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	s := string(xmlBytes)
	for _, want := range []string{
		"BypassTPMCheck",
		"BypassSecureBootCheck",
		"BypassRAMCheck",
		"BypassNRO",
		"PreventDeviceEncryption",
		"<ProtectYourPC>3</ProtectYourPC>",
		"<Name>AdminUser</Name>",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("generated XML missing expected snippet %q", want)
		}
	}
}

func TestUnattendUsernameSanitizationEdgeCases(t *testing.T) {
	// Symbol-only username must not emit an empty <unattend> XML.
	if out, err := Generate(Options{LocalUsername: "!!!@@@###"}); err != nil || out != nil {
		t.Fatalf("expected nil output for symbol-only username, got len=%d err=%v", len(out), err)
	}

	// Multi-byte UTF-8 characters + >20 chars must produce valid XML without mid-rune corruption.
	out, err := Generate(Options{LocalUsername: "ééééééééééAdmin_User_1234567890"})
	if err != nil {
		t.Fatalf("Generate failed for UTF-8 username: %v", err)
	}
	if !strings.Contains(string(out), "<Name>Admin_User_123456789</Name>") {
		t.Fatalf("unexpected sanitized username in XML:\n%s", string(out))
	}
}
