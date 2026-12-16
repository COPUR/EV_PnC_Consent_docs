package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

func TestWalkingSkeletonCliSmokeAndReadmeDora(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	binPath := filepath.Join(t.TempDir(), "consent-docs-check")
	buildCmd := exec.Command("go", "build", "-o", binPath, "./cmd/consent-docs-check")
	buildCmd.Dir = root
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build consent-docs-check CLI: %v\n%s", err, string(out))
	}

	runCmd := exec.Command(binPath)
	runCmd.Dir = root
	out, err := runCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run consent-docs-check CLI smoke test: %v\n%s", err, string(out))
	}
	if !strings.Contains(string(out), "consent-docs-check: OK") {
		t.Fatalf("expected CLI smoke output to contain 'consent-docs-check: OK', got %q", string(out))
	}

	readmeBytes, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	readme := string(readmeBytes)
	requiredSections := []string{
		"CON Consent",
		"## How to Run",
		"## How to Test",
		"## DORA Baseline",
		"2026-10-27T20:44:09Z",
	}
	for _, want := range requiredSections {
		if !strings.Contains(readme, want) {
			t.Fatalf("README.md missing required walking-skeleton section/marker %q", want)
		}
	}

	diagramsDir := filepath.Join(root, "architecture", "diagrams")
	entries, err := os.ReadDir(diagramsDir)
	if err != nil {
		t.Fatalf("read diagrams dir: %v", err)
	}
	pumlCount := 0
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".puml") {
			pumlCount++
			svgName := strings.TrimSuffix(entry.Name(), ".puml") + ".svg"
			if _, statErr := os.Stat(filepath.Join(diagramsDir, svgName)); statErr != nil {
				t.Fatalf("diagram %s missing rendered SVG %s: %v", entry.Name(), svgName, statErr)
			}
		}
	}
	if pumlCount < 2 {
		t.Fatalf("expected >= 2 PlantUML diagrams, found %d", pumlCount)
	}
}
