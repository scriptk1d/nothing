// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package lockscreen

import "testing"

type staticVerifier struct {
	secret string
}

func (v *staticVerifier) Configured() bool { return v.secret != "" }
func (v *staticVerifier) Set(secret string) error {
	v.secret = secret
	return nil
}
func (v *staticVerifier) Verify(secret string) (bool, error) {
	return secret == v.secret && v.secret != "", nil
}
func (v *staticVerifier) Clear() { v.secret = "" }

func TestLockscreenWhitespacePreservedAndClear(t *testing.T) {
	st := NewState()
	secret := "  pass 123  "
	if err := st.SetPassword(secret); err != nil {
		t.Fatalf("SetPassword failed: %v", err)
	}
	if !st.VerifyPassword(secret) {
		t.Fatal("expected exact whitespace-padded password to verify")
	}
	if st.VerifyPassword("pass 123") {
		t.Fatal("expected trimmed password not to match whitespace-padded secret")
	}
	st.Clear()
	if st.HasPassword() {
		t.Fatal("expected HasPassword() to be false after Clear()")
	}
}

func TestLockscreenCustomCredentialVerifier(t *testing.T) {
	v := &staticVerifier{secret: "custom-token"}
	st := NewState()
	st.Verifier = v
	if !st.HasPassword() {
		t.Fatal("expected custom verifier to report configured")
	}
	if !st.VerifyPassword("custom-token") {
		t.Fatal("expected custom verifier to accept matching token")
	}
	if st.VerifyPassword("wrong") {
		t.Fatal("expected custom verifier to reject wrong token")
	}
}
