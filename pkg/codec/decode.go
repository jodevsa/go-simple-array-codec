package codec

import (
	"encoding/binary"
	"fmt"
	"io"
)

func decodeStream(r io.Reader) (DataInput, error) {
	var count uint16
	if err := binary.Read(r, binary.LittleEndian, &count); err != nil {
		return nil, err
	}

	if count > MaxItemsPerArray {
		return nil, fmt.Errorf("%w:%s", ErrDecodeFailed, "maximum array limit reached")
	}

	var output = make(DataInput, count)

	for i := uint16(0); i < count; i++ {
		var typeValue ValueType
		if err := binary.Read(r, binary.LittleEndian, &typeValue); err != nil {
			return nil, err
		}
		switch typeValue {
		case TypeInteger:
			var v int32
			if err := binary.Read(r, binary.LittleEndian, &v); err != nil {
				return nil, err
			}
			output[i] = v
			continue
		case TypeString8:
			var strLengthInBytes uint8
			if err := binary.Read(r, binary.LittleEndian, &strLengthInBytes); err != nil {
				return nil, err
			}

			b := make([]byte, strLengthInBytes)
			if _, err := io.ReadFull(r, b); err != nil {
				return nil, err
			}
			output[i] = string(b)
			continue
		case TypeString16:
			var strLengthInBytes uint16
			if err := binary.Read(r, binary.LittleEndian, &strLengthInBytes); err != nil {
				return nil, err
			}

			b := make([]byte, strLengthInBytes)
			if _, err := io.ReadFull(r, b); err != nil {
				return nil, err
			}
			output[i] = string(b)
			continue
		case TypeString22:
			var v0 uint16
			if err := binary.Read(r, binary.LittleEndian, &v0); err != nil {
				return nil, err

			}
			var v1 uint8
			if err := binary.Read(r, binary.LittleEndian, &v1); err != nil {
				return nil, err

			}
			length := (uint32(v0) << 6) | uint32(v1&0x3F)

			b := make([]byte, length)
			if _, err := io.ReadFull(r, b); err != nil {
				return nil, err
			}
			output[i] = string(b)
			continue
		case TypeString32:
			var strLengthInBytes uint32
			if err := binary.Read(r, binary.LittleEndian, &strLengthInBytes); err != nil {
				return nil, err
			}
			// check if str length is valid to avoid malicious or corrupted input
			if strLengthInBytes > MaxStringBytes {
				return nil, fmt.Errorf("%w:%s", ErrDecodeFailed, "str length is not valid")
			}

			b := make([]byte, strLengthInBytes)
			if _, err := io.ReadFull(r, b); err != nil {
				return nil, err
			}
			output[i] = string(b)
			continue
		case TypeDataInput:
			decodedDataInput, err := decodeStream(r)
			if err != nil {
				return nil, err
			}
			output[i] = decodedDataInput
			continue
		default:
			return nil, fmt.Errorf("%w: %T", ErrTypeNotSupported, typeValue)
		}
	}

	return output, nil

}
