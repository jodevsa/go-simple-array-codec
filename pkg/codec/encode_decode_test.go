package codec

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestEncodeDecode(t *testing.T) {
	tests := []struct {
		name                string
		input               DataInput
		expectedError       error
		expectedSizeInBytes int
	}{
		{
			name:  "able to encode/decoded an empty array",
			input: DataInput{},
		},
		{
			name:  "able to encode/decoded a int32",
			input: DataInput{int32(23)},
		},
		{
			name:  "able to encode/decoded largest int32 value",
			input: DataInput{int32(math.MaxInt32)},
		},
		{
			name:  "able to encode/decoded a string",
			input: DataInput{"hello world!"},
		},
		{
			name:  "able to encode/decoded a huge string",
			input: DataInput{stretchText("hello 🔥😀!", 1_000_000)},
		},
		{
			name:  "able to encode/decoded a string of emoji that takes 4 bytes",
			input: DataInput{stretchText("🚀", 1_000_000)},
		},
		{
			name:          "not able to encode a string with more than 1 million runes",
			input:         DataInput{stretchText("hello 🔥😀!", 1_000_001)},
			expectedError: ErrStringTooLong,
		},
		{
			name:          "not able to encode a int that is not of type int32",
			input:         DataInput{1},
			expectedError: ErrTypeNotSupported,
		},
		{
			name:  "able to encode nesting up to 100 levels",
			input: createNestedDataInput(100),
		},
		{
			name:          "not able to encode nesting more than 100 levels",
			input:         createNestedDataInput(101),
			expectedError: ErrMaxNestingReached,
		},
		{
			name:                "int32 values encoded with minimal overhead (1B type + 4B value each, +2B array header)",
			input:               DataInput{int32(1)},
			expectedSizeInBytes: 7,
		},
		{
			name:                "two int32 values encoded with minimal overhead (1B type + 4B value each + 2B array header",
			input:               DataInput{int32(1), int32(math.MaxInt32)},
			expectedSizeInBytes: 12,
		},
		{
			name:                "short string values encoded with minimal overhead (1B type + 1B str length, 1B 'a', +2B array header)",
			input:               DataInput{"a"},
			expectedSizeInBytes: 5,
		},
		{
			name:                "short string value encoded with minimal overhead (1B type + 1B str length, 4B '🔥', +2B array header)",
			input:               DataInput{"🔥"},
			expectedSizeInBytes: 8,
		},
		{
			name:                "each nested DataInput has a 3B overhead (1 B for type and 2 bytes for array length). first level DataInput has 2B overhead (array length)",
			input:               DataInput{DataInput{DataInput{DataInput{}}}},
			expectedSizeInBytes: 11,
		},
		{
			name:  "str of lengths between 0 and 255 consume 1 byte overhead for string length field",
			input: DataInput{stretchText("A", 255)},
			expectedSizeInBytes: 0 +
				// array header (2 bytes)
				2 +
				// value type (1 byte)
				1 +
				// string length (stored in 1 byte)
				1 +
				// actual string
				len(stretchText("A", 255)),
		},
		{
			name:  "str of lengths between 256 and 65_536 consume 2 byte overhead for string length field",
			input: DataInput{stretchText("A", 256)},
			expectedSizeInBytes: 0 +
				// array header (2 bytes)
				2 +
				// value type (1 byte)
				1 +
				// string length (stored in 2 bytes)
				2 +
				// actual string
				len(stretchText("A", 256)),
		},
		{
			name:  "str of lengths between 65_536 and 65_790 consume 3 byte overhead for string length field",
			input: DataInput{stretchText("A", 65_536)},
			expectedSizeInBytes: 0 +
				// array header (2 bytes)
				2 +
				// value type (1 byte)
				1 +
				// string length (stored in 3 bytes)
				3 +
				// actual string
				len(stretchText("A", 65_536)),
		},
		{
			name:  "str of lengths between 65_790 and 1_000_000 consume 4 byte overhead for string length field",
			input: DataInput{stretchText("A", 1_000_000)},
			expectedSizeInBytes: 0 +
				// array header (2 bytes)
				2 +
				// value type (1 byte)
				1 +
				// string length (stored in 4 bytes)
				4 +
				// actual string
				len(stretchText("A", 1_000_000)),
		},
		{
			name:  "str of lengths between 65_790 and 1_000_000 consume 4 byte overhead for string length field",
			input: DataInput{stretchText("🚀", 1_000_000)},
			expectedSizeInBytes: 0 +
				// array header (2 bytes)
				2 +
				// value type (1 byte)
				1 +
				// string length (stored in 4 bytes)
				4 +
				// actual string
				len(stretchText("🚀", 1_000_000)),
		},
		{
			name:  "able to encode/decoded an empty array",
			input: DataInput{DataInput{DataInput{DataInput{DataInput{DataInput{}}}}}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			enc, err := Encode(tt.input)
			if err != nil {
				if errors.Is(err, tt.expectedError) {
					return
				}
				t.Fatalf("encode: %v", err)
			}

			if tt.expectedSizeInBytes != 0 {
				if tt.expectedSizeInBytes != len(enc) {
					t.Fatalf("got encoded size %d bytes, expected %d", len(enc), tt.expectedSizeInBytes)
				}
			}
			out, err := Decode(enc)
			if err != nil {
				t.Fatalf("decode: %v", err)
			}

			if !reflect.DeepEqual(out, tt.input) {
				t.Fatalf("got %#v; want %#v", out, tt.input)
			}
		})
	}

}

func stretchText(text string, target int) string {
	runes := []rune(text)
	if len(runes) >= target {
		return text[:target]
	}

	out := make([]rune, 0, target)
	for len(out) < target {
		remaining := target - len(out)
		if remaining < len(runes) {
			out = append(out, runes[:remaining]...)
			break
		}
		out = append(out, runes...)
	}

	return string(out)
}

func createNestedDataInput(levels int) DataInput {
	if levels <= 0 {
		return DataInput{}
	}

	// start with innermost child
	child := DataInput{}

	// wrap it inside parents iteratively
	for i := 0; i < levels; i++ {
		child = DataInput{child}
	}

	return child
}
