package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Store struct {
	root string
}

func New(root string) *Store {
	return &Store{root: root}
}

func (s *Store) resolve(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path must not be empty")
	}
	if filepath.IsAbs(path) {
		return "", fmt.Errorf("path must be relative, got absolute path %q", path)
	}
	clean := filepath.Clean(path)
	full := filepath.Join(s.root, clean)
	rel, err := filepath.Rel(s.root, full)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes store root: %q", path)
	}
	if filepath.Ext(clean) != ".md" {
		return "", fmt.Errorf("path must point to a .md file: %q", path)
	}
	return full, nil
}

// Path resolves a relative summary path to its absolute full path on disk.
func (s *Store) Path(path string) (string, error) {
	return s.resolve(path)
}

func (s *Store) Save(path, content string) error {
	full, err := s.resolve(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, []byte(content), 0o644)
}

func (s *Store) Read(path string) (string, error) {
	full, err := s.resolve(path)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *Store) List() ([]string, error) {
	var files []string
	err := filepath.WalkDir(s.root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(d.Name(), ".md") {
			rel, err := filepath.Rel(s.root, path)
			if err != nil {
				return err
			}
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func (s *Store) Update(path, section, newContent, mode string) error {
	full, err := s.resolve(path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return err
	}
	updated, changed := updateSection(string(data), section, newContent, mode)
	if err := os.WriteFile(full, []byte(updated), 0o644); err != nil {
		return err
	}
	if !changed {
		return fmt.Errorf("section %q not found; appended it at the end", section)
	}
	return nil
}

const headingPrefix = "## "

func updateSection(content, section, newContent, mode string) (string, bool) {
	target := headingPrefix + strings.TrimSpace(section)
	lines := strings.Split(content, "\n")
	startIdx := -1
	for i, line := range lines {
		if line == target {
			startIdx = i
			break
		}
	}

	// Section not found: append it at the end.
	if startIdx == -1 {
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += "\n" + target + "\n" + newContent + "\n"
		return content, false
	}

	// Find end of section body: next line starting with "## ".
	endIdx := len(lines)
	for i := startIdx + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], headingPrefix) {
			endIdx = i
			break
		}
	}

	var body []string
	for _, l := range lines[startIdx+1 : endIdx] {
		if strings.TrimSpace(l) != "" {
			body = append(body, l)
		}
	}

	var newBody string
	switch mode {
	case "append":
		if len(body) > 0 {
			newBody = strings.Join(body, "\n") + "\n" + strings.Trim(newContent, "\n")
		} else {
			newBody = strings.Trim(newContent, "\n")
		}
	default:
		newBody = strings.Trim(newContent, "\n")
	}

	out := append([]string{}, lines[:startIdx]...)
	out = append(out, target)
	out = append(out, newBody)
	if endIdx < len(lines) && strings.HasPrefix(lines[endIdx], headingPrefix) {
		out = append(out, "")
	}
	out = append(out, lines[endIdx:]...)
	return strings.Join(out, "\n"), true
}
