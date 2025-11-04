package codec

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// encodeDataInput serializes a DataInput slice into a binary string.
//
// Wire format:
// - 2 bytes: Array length (uint16)
// - Repeated per element in the Array:
//   - 1 byte: type tag (TypeInteger, TypeString8, TypeString16, TypeString22,
//     TypeString32, or TypeDataInput)
//   - Payload by tag:
//   - TypeInteger: 4 bytes int32 (little-endian).
//   - TypeString8 : 1 byte length (bytes), then UTF-8 bytes (value).
//   - TypeString16: 2 bytes length (uint16), then UTF-8 bytes (value).
//   - TypeString22: 22-bit length = 2 bytes high bits (uint16) +
//     1 byte low 6 bits (upper 2 bits must be zero), then UTF-8 bytes.
//   - TypeString32: 4 bytes length (uint32), then UTF-8 bytes.
//   - TypeDataInput: recursively encoded DataInput bytes (which themselves
//     start with a 2-byte element count).
//
// Notes:
//   - String lengths are in BYTES of the UTF-8 encoding (not runes).
//   - Nesting depth is limited by MaxNestedLevels (100).
//   - Arrays larger than MaxItemsPerArray are rejected (10_0000).
//   - The structure is not seekable. Decoding must be sequential. The limitation comes from the structure
//     not storing the byte length of each element
func encodeDataInput(toSend DataInput, level int) (string, error) {

	// Do not aloow encoding more than 1_000 in a DataInput
	if len(toSend) > MaxItemsPerArray {
		return "", fmt.Errorf("toSend too long")
	}
	var buf bytes.Buffer
	// Step 1: Write the number of elements (2 bytes, little-endian).
	err := binary.Write(&buf, binary.LittleEndian, uint16(len(toSend)))
	if err != nil {
		return "", err
	}

	for _, elem := range toSend {
		switch elem := elem.(type) {
		case int32:
			err = writeInt32IntoBuffer(&buf, elem)
		case string:
			err = writeStringIntoBuffer(&buf, elem)
		case DataInput:
			err = writeDataInputToBuffer(&buf, elem, level)
		default:
			return "", fmt.Errorf("%w: %T", ErrTypeNotSupported, elem)
		}

		if err != nil {
			return "", err
		}

	}

	return buf.String(), nil
}

// writeDataInputToBuffer serializes a DataInput array into the buffer.
// It first writes a 2-byte unsigned integer representing the number of elements.
// Then, for each element, it writes its type tag followed by its encoded value.
// Nested DataInput arrays are encoded recursively.
// The encoding is not seekable
func writeDataInputToBuffer(buf *bytes.Buffer, input DataInput, level int) error {
	err := WriteTypeIntoBuffer(buf, TypeDataInput)
	if err != nil {
		return err
	}

	if level+1 > MaxNestedLevels {
		return fmt.Errorf("%w: %T", ErrMaxNestingReached, level+1)
	}

	encoded, err := encodeDataInput(input, level+1)
	if err != nil {
		return err
	}
	err = binary.Write(buf, binary.LittleEndian, []byte(encoded))
	if err != nil {
		return err
	}

	return nil
}

func WriteTypeIntoBuffer(buff *bytes.Buffer, t ValueType) error {
	err := binary.Write(buff, binary.LittleEndian, uint8(t))
	if err != nil {
		return err
	}

	return nil
}
