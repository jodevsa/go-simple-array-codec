package codec

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"unicode/utf8"
)

// writeStringIntoBuffer writes a UTF-8 encoded string into the buffer.
// It first writes a 1-byte type tag (TypeString* depending on length), followed by:
//
//   - 1 byte for short strings (TypeString8)
//
//   - 2 bytes for medium strings (TypeString16)
//
//   - 3 bytes for long strings   (TypeString22)
//
//   - 4 bytes for very long strings (TypeString32)
//
//     Distinguishing the strings with different types based on their length kind of simplify things (not having to write a
//
// varint)
// The length field specifies how many bytes of UTF-8 data follow,
// and is immediately followed by the raw UTF-8 bytes representing the string.
func writeStringIntoBuffer(buf *bytes.Buffer, elem string) error {
	strLen := utf8.RuneCountInString(elem)
	if strLen > MaxStringLength {
		return fmt.Errorf("%w: %d", ErrStringTooLong, strLen)
	}
	strType, err := stringValueType(elem)

	if err != nil {
		return err
	}

	// write type
	err = WriteTypeIntoBuffer(buf, strType)
	if err != nil {
		return err
	}

	switch strType {
	case TypeString8:
		err = binary.Write(buf, binary.LittleEndian, uint8(len(elem)))
	case TypeString16:
		err = binary.Write(buf, binary.LittleEndian, uint16(len(elem)))
	case TypeString22:
		l := len(elem)
		v0 := uint16(l >> 6)  // top 16 bits
		v1 := uint8(l & 0x3F) // lower 6 bits
		err = binary.Write(buf, binary.LittleEndian, v0)
		if err != nil {
			return err
		}
		err = binary.Write(buf, binary.LittleEndian, v1)
	case TypeString32:
		err = binary.Write(buf, binary.LittleEndian, uint32(len(elem)))
	}

	if err != nil {
		return err
	}
	// write value
	err = binary.Write(buf, binary.LittleEndian, []byte(elem))
	if err != nil {
		return err
	}

	return nil
}

func stringValueType(str string) (ValueType, error) {
	length := len(str)
	switch {
	case length <= math.MaxUint8:
		return TypeString8, nil
	case length <= math.MaxUint16:
		return TypeString16, nil
	case uint32(length) <= math.MaxUint16+math.MaxUint8:
		return TypeString22, nil
	case length <= math.MaxUint32:
		return TypeString32, nil
	default:
		return 0, fmt.Errorf("string too large: %d bytes", length)
	}
}
