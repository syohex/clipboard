//go:build linux

package clipboard

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const (
	wslEnvName            = "WSLENV"
	wslClipboardPath      = "/mnt/c/Windows/System32/clip.exe"
	linuxClipboardCommand = "xsel"
)

func isWSL() bool {
	_, exists := os.LookupEnv(wslEnvName)
	return exists
}

func writeOnWSL(s string) error {
	if _, err := os.Stat(wslClipboardPath); err != nil {
		if os.IsNotExist(err) {
			return errors.New("WSL clipboard utility not found")
		}
		return err
	}

	bs, err := toUTF16LE(s)
	if err != nil {
		return nil
	}

	cmd := exec.Command(wslClipboardPath)
	cmd.Stdin = bytes.NewReader(bs)
	return cmd.Run()
}

func write(text string) error {
	if isWSL() {
		return writeOnWSL(text)
	}

	if _, err := exec.LookPath(linuxClipboardCommand); err != nil {
		return fmt.Errorf("clipboard command %s not found: %w", linuxClipboardCommand, err)
	}

	cmd := exec.Command(linuxClipboardCommand, "--input", "--clipboard")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
