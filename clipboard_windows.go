//go:build windows

package clipboard

import (
	"bytes"
	"fmt"
	"os/exec"
)

func write(text string) error {
	if _, err := exec.LookPath("clip.exe"); err != nil {
		return fmt.Errorf("clip.exe not found: %w", err)
	}

	bs, err := toUTF16LE(text)
	if err != nil {
		return err
	}

	cmd := exec.Command("clip.exe")
	cmd.Stdin = bytes.NewReader(bs)
	return cmd.Run()
}
