package filter

import (
	"fmt"
	"os"
)

func ValidationDirectory(path string) (bool, error) {
	info, err := os.Stat(path)

	if os.IsNotExist(err) {
		return false, fmt.Errorf("directory %s not found", path)
	}

	if err != nil {
		return false, err
	}

	if !info.IsDir() {
		return false, fmt.Errorf("the path %s is not a directory", path)
	}

	return true, nil
}
