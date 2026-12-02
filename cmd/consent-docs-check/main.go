// Command consent-docs-check validates RC-* requirement coverage and relative Markdown links.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reReqID = regexp.MustCompile(`\bRC-[A-Z]+-\d{3}\b`)
	reLink  = regexp.MustCompile(`!?\[[^\]]*\]\(([^)]+)\)`)
)

func validate(root string) []string {
	var errs []string
	specPath := filepath.Join(root, "specs", "roaming-consent-spec.md")
	b, err := os.ReadFile(specPath)
	if err != nil {
		return []string{fmt.Sprintf("read %s: %v", specPath, err)}
	}
	ids := map[string]bool{}
	for _, m := range reReqID.FindAllString(string(b), -1) {
		ids[m] = true
	}
	if len(ids) < 31 {
		errs = append(errs, fmt.Sprintf("expected >= 31 unique RC-* requirement IDs in specs/roaming-consent-spec.md, got %d", len(ids)))
	}

	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, werr error) error {
		if werr != nil {
			errs = append(errs, werr.Error())
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.ToLower(filepath.Ext(d.Name())) != ".md" {
			return nil
		}
		data, rerr := os.ReadFile(path)
		if rerr != nil {
			errs = append(errs, fmt.Sprintf("read %s: %v", path, rerr))
			return nil
		}
		dir := filepath.Dir(path)
		for _, sub := range reLink.FindAllStringSubmatch(string(data), -1) {
			target := strings.TrimSpace(sub[1])
			if idx := strings.IndexAny(target, " \t"); idx >= 0 {
				target = target[:idx]
			}
			target = strings.Trim(target, "<>")
			if target == "" || strings.HasPrefix(target, "#") ||
				strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") ||
				strings.HasPrefix(target, "mailto:") {
				continue
			}
			if hash := strings.IndexByte(target, '#'); hash >= 0 {
				target = target[:hash]
			}
			if target == "" {
				continue
			}
			resolved := filepath.Join(dir, filepath.FromSlash(target))
			if _, serr := os.Stat(resolved); serr != nil {
				rel, _ := filepath.Rel(root, path)
				errs = append(errs, fmt.Sprintf("%s: broken relative link %q", filepath.ToSlash(rel), target))
			}
		}
		return nil
	})
	return errs
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "getwd: %v\n", err)
		os.Exit(1)
	}
	errs := validate(root)
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "ERROR: %s\n", e)
		}
		os.Exit(1)
	}
	fmt.Println("consent-docs-check: OK")
}
