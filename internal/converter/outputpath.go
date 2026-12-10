package converter

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const suffix = "_converted"

func Next(inputPath string) (string, error) {
	dir := filepath.Dir(inputPath)
	base := filepath.Base(inputPath)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	if name == "" {
		return "", errors.New("input file's name is empty")
	}

	for i := 0; ; i++ {
		candidate := name + suffix
		if i > 0 {
			candidate = fmt.Sprintf("%s%s_%d", name, suffix, i)
		}
		full := filepath.Join(dir, candidate+".pdf")

		_, err := os.Lstat(full)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return full, nil
		case err != nil:
			return "", fmt.Errorf("file check %q: %w", full, err)
		}
	}
}
