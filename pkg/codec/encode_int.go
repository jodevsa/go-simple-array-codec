package codec

import (
	"bytes"
	"encoding/binary"
)

// writeInt32IntoBuffer writes an int32 value into the buffer.
// It first writes a 1-byte type tag (TypeInteger) followed by the 4-byte int32 value.
func writeInt32IntoBuffer(buff *bytes.Buffer, input int32) error {
	// write type
	err := WriteTypeIntoBuffer(buff, TypeInteger)
	if err != nil {
		return err
	}
	// write int32
	return binary.Write(buff, binary.LittleEndian, input)
}
