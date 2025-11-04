package codec

import "bytes"

// Encode takes a DataInput (which contains an Array of DataInput, int32, or String)
// and serializes it into a binary-encoded string representation.
//
// The actual encoding logic is delegated to encodeDataInput, which performs
// recursive encoding of nested structures. The second argument (0) is the
// initial nesting depth level.
func Encode(toSend DataInput) (string, error) {
	return encodeDataInput(toSend, 0)
}

// Decode takes a binary-encoded string (produced by Encode) and reconstructs
// the original DataInput structure.
//
// It wraps the input string in a bytes.Reader to treat it as a byte stream,
// then calls decodeStream, which reads from that stream and decodes the data
// according to the same binary format used in Encode.
func Decode(input string) (DataInput, error) {
	r := bytes.NewReader([]byte(input))
	return decodeStream(r)
}
