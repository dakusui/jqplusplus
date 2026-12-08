package internal

import (
	"fmt"
	"path/filepath"
	"strings"
)

func formatCirculatingFileLoop(visitedFiles []string, baseDir string) string {
	circulatingFiles := strings.Join(Map(visitedFiles,
		func(in string) string {
			if baseDir != "" && strings.HasPrefix(in, baseDir) {
				return strings.TrimPrefix(strings.TrimPrefix(in, baseDir), string(filepath.Separator))
			}
			return in
		}), " -> ")
	return circulatingFiles
}

func composeInheritanceResolutionErr(err error, level string) error {
	msg := fmt.Sprintf("failed to resolve %s-level inheritances", level)
	if !strings.Contains(string(err.Error()), msg) {
		return fmt.Errorf("%v: %s", err, msg)
	}
	return err
}
