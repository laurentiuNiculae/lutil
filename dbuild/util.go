package dbuild

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func sqlFilesInOrder(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, fmt.Errorf("could not read migrations folder %q: %w", folder, err)
	}

	var paths []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			paths = append(paths, filepath.Join(folder, e.Name()))
		}
	}

	if len(paths) == 0 {
		return nil, fmt.Errorf("no .sql files found in migrations folder %q", folder)
	}

	sort.Strings(paths)
	return paths, nil
}

func randomDBName() (string, error) {
	b := make([]byte, 6) // 12 hex chars
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "tmp_" + hex.EncodeToString(b), nil
}