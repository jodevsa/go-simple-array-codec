package main

import (
	"fmt"
	"github.com/jodevsa/go-tlv-codec-example/pkg/codec"
)

func main() {
	beforeEncoding := codec.DataInput{"foo", int32(64), "hey", codec.DataInput{"A"}}
	encoded, _ := codec.Encode(beforeEncoding)

	fmt.Println("encoded '", beforeEncoding, "'", "to '", encoded, "'")
	d, _ := codec.Decode(encoded)

	fmt.Println("decoded '", encoded, "'", "to '", d, "'")
}
