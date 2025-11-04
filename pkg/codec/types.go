package codec

import "errors"

type ValueType uint8

const (
	TypeInteger   ValueType = 0
	TypeString8   ValueType = 1 // length fits in uint8  (0–255)
	TypeString16  ValueType = 2 // length fits in uint16 (0–65,535)
	TypeString22  ValueType = 3 // length fits in uint22 (0–65,535)
	TypeString32  ValueType = 4 // length fits in uint32 (0–4,294,967,295)
	TypeDataInput ValueType = 6
)

type Value any

type DataInput []Value

var (
	ErrTypeNotSupported  = errors.New("type not supported")
	ErrStringTooLong     = errors.New("string too long")
	ErrMaxNestingReached = errors.New("max nesting reached")
	ErrDecodeFailed      = errors.New("failed to decode value")
)

const (
	MaxStringLength  = 1_000_000
	MaxItemsPerArray = 1_000
	MaxStringBytes   = MaxStringLength * 4
	MaxNestedLevels  = 100
)
