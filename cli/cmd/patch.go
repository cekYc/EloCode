package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type nameMapping struct {
	Original   string `json:"original"`
	Anonymized string `json:"anonymized"`
}

var word = regexp.MustCompile(`[\p{L}\p{N}_]+`)

// restoreNames translates code written against the anonymized names (func_1,
// var_2) back to the names used in the local file.
func restoreNames(code string, mappings []nameMapping) string {
	originals := make(map[string]string, len(mappings))
	for _, m := range mappings {
		originals[m.Anonymized] = m.Original
	}
	return word.ReplaceAllStringFunc(code, func(name string) string {
		if original, ok := originals[name]; ok {
			return original
		}
		return name
	})
}

// writePatch saves a solution and returns the path of the written file and, when
// the original was replaced, of its backup.
//
// If secrets were redacted before sharing, the solution contains placeholders
// where the real values belong. It is then saved next to the original instead of
// replacing it.
func writePatch(file, code string, secretsRedacted int) (written, backup string, err error) {
	info, err := os.Stat(file)
	if err != nil {
		return "", "", err
	}
	original, err := os.ReadFile(file)
	if err != nil {
		return "", "", err
	}

	code = strings.TrimRight(strings.ReplaceAll(code, "\r\n", "\n"), "\n") + "\n"
	if strings.Contains(string(original), "\r\n") {
		code = strings.ReplaceAll(code, "\n", "\r\n")
	}

	if secretsRedacted > 0 {
		ext := filepath.Ext(file)
		written = strings.TrimSuffix(file, ext) + ".fixed" + ext
		return written, "", os.WriteFile(written, []byte(code), info.Mode())
	}

	backup, err = backUp(file, original, info.Mode())
	if err != nil {
		return "", "", fmt.Errorf("back up %s: %w", file, err)
	}
	return file, backup, os.WriteFile(file, []byte(code), info.Mode())
}

// backUp never replaces an earlier backup.
func backUp(file string, content []byte, mode os.FileMode) (string, error) {
	for i := 0; ; i++ {
		path := file + ".bak"
		if i > 0 {
			path = fmt.Sprintf("%s.bak%d", file, i)
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(content)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		return path, err
	}
}
