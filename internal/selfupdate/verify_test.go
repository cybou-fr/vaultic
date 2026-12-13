package selfupdate

import (
	"os"
	"testing"
)

// The checksum list and its detached signature come from the upstream
// https://github.com/restic/restic/releases/tag/v0.19.1 release.
func TestVerifyReleaseSignature(t *testing.T) {
	data, err := os.ReadFile("testdata/SHA256SUMS")
	if err != nil {
		t.Fatal(err)
	}
	sig, err := os.ReadFile("testdata/SHA256SUMS.asc")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := GPGVerify(data, sig); err != nil || !ok {
		t.Fatalf("valid upstream signature rejected: %v", err)
	}
	if ok, err := GPGVerify(data, sig[:len(sig)/2]); err == nil || ok {
		t.Fatal("accepted a truncated signature")
	}
	data[0] ^= 1
	if ok, err := GPGVerify(data, sig); err == nil || ok {
		t.Fatal("accepted a modified checksum list")
	}
}
