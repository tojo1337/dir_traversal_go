package modules

import (
	"demo-thread/src/handleerror"
	"os"
	"path/filepath"
)

func SingleDirTrav(entry string) []string {
	var fileList []string
	dirList := []string{entry}

	for len(dirList) > 0 {
		newList := []string{}

		for _, item := range dirList {
			entries, err := os.ReadDir(item)
			handleerror.Handler(err)

			for _, entry := range entries {
				fp := filepath.Join(item, string(filepath.Separator), entry.Name())
				if entry.IsDir() {
					newList = append(newList, fp)
				} else {
					fileList = append(fileList, fp)
				}
			}
		}

		dirList = newList
	}
	return fileList
}
