package installer

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/quiro90/liteSpec/internal/ui"
)

// checkPath returns the information of a file or directory, or nil when it
// does not exist. It walks each component so existing links (including Windows
// junctions) are rejected even if their targets are inside the project.
func checkPath(root *os.Root, name string, directory, removing bool, lang ui.Language) (fs.FileInfo, error) {
	current := ""
	for part := range strings.SplitSeq(name, "/") {
		current = path.Join(current, part)
		info, err := root.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return nil, fmt.Errorf(lang.Text("no se admiten enlaces o junctions: %s", "links and junctions are unsupported: %s"), current)
		}
		if current != name || directory {
			if !info.IsDir() {
				if removing && current != name {
					return nil, nil
				}
				return nil, fmt.Errorf(lang.Text("se esperaba una carpeta en %s", "expected a directory at %s"), current)
			}
		} else if !info.Mode().IsRegular() {
			return nil, fmt.Errorf(lang.Text("se esperaba un archivo en %s", "expected a file at %s"), current)
		}
		if current == name {
			return info, nil
		}
	}
	return nil, fmt.Errorf(lang.Text("ruta inválida: %q", "invalid path: %q"), name)
}

// isDirectory reports whether name is a real directory, reached without links.
func isDirectory(root *os.Root, name string) bool {
	info, _ := checkPath(root, name, true, false, ui.Spanish)
	return info != nil
}

// writeFile creates or replaces a file, with its parent folders.
func writeFile(root *os.Root, name string, data []byte, lang ui.Language) error {
	if _, err := checkPath(root, name, false, false, lang); err != nil {
		return err
	}
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	return replaceFile(root, name, data, nil, lang)
}

// replaceFile prepares the complete replacement alongside its destination
// before renaming, and verifies the result.
func replaceFile(root *os.Root, name string, data []byte, preserve fs.FileInfo, lang ui.Language) error {
	directory, err := root.OpenRoot(path.Dir(name))
	if err != nil {
		return err
	}
	defer directory.Close()
	name = path.Base(name)
	temporary := ".litespec-" + rand.Text() + ".tmp"
	file, err := directory.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	defer directory.Remove(temporary)
	_, writeErr := file.Write(data)
	if preserve != nil && writeErr == nil {
		writeErr = file.Chmod(preserve.Mode().Perm())
	}
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	if err := renameInDirectory(directory, temporary, name); err != nil {
		return err
	}
	actual, err := directory.ReadFile(name)
	if err != nil {
		return err
	}
	if !bytes.Equal(actual, data) {
		return fmt.Errorf(lang.Text("falló la verificación de %s", "verification failed for %s"), name)
	}
	return nil
}

func renameInDirectory(directory *os.Root, from, to string) error {
	err := directory.Rename(from, to)
	const invalidWindowsHandle = syscall.Errno(6)
	if runtime.GOOS != "windows" || !errors.Is(err, invalidWindowsHandle) {
		return err
	}
	// Some Windows sandboxes reject the handle-relative rename. Keep the
	// directory open (without delete sharing) and verify the named directory
	// before retrying the same-directory replacement through Win32.
	held, heldErr := directory.Stat(".")
	named, namedErr := os.Stat(directory.Name())
	if heldErr != nil || namedErr != nil || !os.SameFile(held, named) {
		return err
	}
	return os.Rename(filepath.Join(directory.Name(), from), filepath.Join(directory.Name(), to))
}
