package updaterkit

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// discardLeftovers removes a folder that still holds files Windows refuses to delete: the
// image of a running program, typically a «.old» one replaced by an update. Such a file can
// still be renamed, so it is moved beside the folder (never to a folder other users write to)
// and handed to later, which deletes it at the next restart. What is moved gets a new name,
// so installing again before the restart loses nothing.
func discardLeftovers(dir string, later func(path string)) error {
	var files []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files = append(files, path)
		}
		return err
	})
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for i, file := range files {
		if os.Remove(file) == nil {
			continue
		}
		aside := filepath.Join(filepath.Dir(filepath.Clean(dir)), fmt.Sprintf("~removed-%d-%d-%s", time.Now().UnixNano(), i, filepath.Base(file)))
		if err := os.Rename(file, aside); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		later(aside)
	}
	return os.RemoveAll(dir)
}
