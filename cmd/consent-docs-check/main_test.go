package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConsentDocsValid(t *testing.T) {
	root := filepath.Join("..", "..")
	if errs := validate(root); len(errs) != 0 {
		t.Fatalf("expected 0 validation errors, got: %v", errs)
	}
}

func TestDetectsBrokenLinkAndInsufficientReqs(t *testing.T) {
	tmp := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmp, "specs"), 0o755)
	_ = os.WriteFile(filepath.Join(tmp, "specs", "roaming-consent-spec.md"), []byte("RC-REV-001 [broken](missing.md)\n"), 0o644)
	errs := validate(tmp)
	if len(errs) < 2 {
		t.Fatalf("expected >= 2 errors (low req count + broken link), got %v", errs)
	}
}
