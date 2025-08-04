package clipboard

import (
	"bytes"
	"encoding/binary"
	"unicode/utf16"
)

func toUTF16LE(s string) ([]byte, error) {
	utf16Data := utf16.Encode([]rune(s))
	buf := new(bytes.Buffer)
	for _, r := range utf16Data {
		if err := binary.Write(buf, binary.LittleEndian, r); err != nil {
			return nil, err
		}
	}

	return buf.Bytes(), nil
}
