package internal

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func SearchPaths() []string {
	v := os.Getenv("JF_PATH")
	if v == "" {
		return []string{""}
	}
	// filepath.SplitList uses the platform's list separator (':' or ';'), so a
	// Windows path such as C:\dir is not torn apart at its drive letter.
	return filepath.SplitList(v)
}

// ResolveFilePath finds the full path of a referenced file from a list of directories.
// This function works in the following way:
// 1. Iterate over the search paths
//  1. Check if the path exists.
//  2. If it exists, check if it is a true file.
//  3. If it is a true file, return it.
//  4. If it is a directory, return an error.
//
// 2. If the file is not found, return an error.
func ResolveFilePath(filename string, baseDir string, searchPaths []string) (string, error) {
	if filepath.IsAbs(filename) {
		return filename, nil
	}
	beginning := 0
	if baseDir != "" {
		beginning = -1
	}
	// Iterate over the search paths
	for i := beginning; i < len(searchPaths); i++ {
		var path string
		if i == -1 {
			path = baseDir
		} else {
			path = searchPaths[i]
		}

		// Check if the path exists.
		// 	If exists, return it.
		fullPath := filepath.Join(path, filename)
		if _, err := os.Stat(fullPath); err == nil {
			// If it is a true file, return it.
			if !os.IsNotExist(err) {
				return fullPath, nil
			}
			// If it is a directory, return an error.3
			return "", fmt.Errorf("file is a directory: %s", fullPath)
		}
	}
	return "", fs.ErrNotExist
}
