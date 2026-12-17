package main

import (
	"fmt"
	"go/format"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func writeGenerated(commandsDir, methodsDir string, g generated) error {
	for pkg, files := range g.TypeFiles {
		for name, src := range files {
			dest := filepath.Join(commandsDir, pkg, name)
			if err := writeFormatted(dest, src); err != nil {
				return err
			}
		}
	}

	for pkg, src := range g.Methods {
		dest := filepath.Join(methodsDir, "design_"+pkg+".gen.go")
		if err := writeFormatted(dest, src); err != nil {
			return err
		}
	}

	return nil
}

func writeFormatted(dest, src string) error {
	formatted, err := format.Source([]byte(src))
	if err != nil {
		_ = os.MkdirAll(filepath.Dir(dest), 0o755)
		_ = os.WriteFile(dest+".invalid", []byte(src), 0o644)
		return fmt.Errorf("gofmt %s: %w", dest, err)
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}

	return os.WriteFile(dest, formatted, 0o644)
}

// removeStale deletes generated files from a previous full run that this run
// did not write. Directories that still hold a non-generated file stay.
func removeStale(commandsDir, methodsDir string, g generated) error {
	_ = os.Remove(filepath.Join(methodsDir, "commands.gen.go"))

	matches, err := filepath.Glob(filepath.Join(methodsDir, "design_*.gen.go"))
	if err != nil {
		return err
	}

	for _, match := range matches {
		base := filepath.Base(match)
		pkg := strings.TrimSuffix(strings.TrimPrefix(base, "design_"), ".gen.go")
		if _, ok := g.Methods[pkg]; ok {
			continue
		}

		if err := os.Remove(match); err != nil && !os.IsNotExist(err) {
			return err
		}
	}

	entries, err := os.ReadDir(commandsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(commandsDir, entry.Name())
		want := g.TypeFiles[entry.Name()]
		dirEntries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, file := range dirEntries {
			if file.IsDir() || !strings.HasSuffix(file.Name(), ".gen.go") {
				continue
			}
			if _, ok := want[file.Name()]; ok {
				continue
			}
			if err := os.Remove(filepath.Join(dir, file.Name())); err != nil && !os.IsNotExist(err) {
				return err
			}
		}

		left, err := os.ReadDir(dir)
		if err != nil {
			return err
		}

		if len(left) == 0 {
			if err := os.Remove(dir); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}

	return nil
}

func importBaseFor(modulePath, commandsDir string) (string, error) {
	modulePath = strings.Trim(path.Clean(modulePath), "/")
	if modulePath == "" || modulePath == "." {
		return "", fmt.Errorf("module path is empty")
	}

	cleaned := path.Clean(filepath.ToSlash(commandsDir))
	if cleaned == "." || cleaned == "" || path.IsAbs(cleaned) || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("commands-dir %q must be a relative path inside the module", commandsDir)
	}

	return path.Join(modulePath, cleaned), nil
}
