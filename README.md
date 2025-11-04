

# Binary Format Specification (for DataInput)

A codec representing an array that can have one of those 3 formats
 
* 32-bit integers.
* UTF-8 strings.
* nested DataInput arrays.


## Endianness

Little-endian. Optimising for modern CPUs

## Top-Level Envelope

| Field              | Type     | Size     | Description                      |
| ------------------ | -------- | -------- | -------------------------------- |
| `count`            | `uint16` | 2 bytes  | Number of elements in the array. |
| `item[0..count-1]` | —        | variable | Sequence of encoded elements.    |

## Typed Value Layout

| Tag    | Type Name              | Payload                                                                                   |
| ------ | ---------------------- |-------------------------------------------------------------------------------------------|
| `0x00` | **Integer (`int32`)**  | `int32` (4 bytes, little-endian)                                                          |
| `0x01` | **String (UTF-8)**     | `uint32 byteLen` (little-endian) + `byteLen` UTF-8 bytes                                  |
| `0x03` | **Nested `DataInput`** | Another `DataInput` block (starts with its own `uint16 count`, no explicit length prefix) |


## Limits & Validation


| Field                 | Limit                               | Enforced by                          |
| --------------------- | ----------------------------------- | ------------------------------------ |
| Array length          | `count ≤ MaxItemsPerArray`          | Checked before encoding              |
| String length         | ≤ `MaxStringLength` runes           | Checked via `utf8.RuneCountInString` |
| On-wire string length | 4-byte `uint32` of UTF-8 byte count | Supports up to ~4 GiB of raw text    |
| Unsupported type      | Any non-handled Go type             | Returns `ErrTypeNotSupported`        |


## Nesting Behavior

* Nested DataInput (tag 0x03) encodes recursively:

  * Starts with its own uint16 count.

*   No separate length prefix. Decoders must parse fully to find the end.

* Limits nesting depth to 100 to prevent stack overflows and excessive recursion.


## Byte Layout Examples

### Input:
```go
DataInput{ int32(42), "hi" }
```
### Wire:
```go

┌────────────┬──────────────────────────────┬──────────────────────────────────────────────────────────┐
│ 00 02      │   00         00 00 00 2A     │ 01          00 00 00 02                68 69             │
│ count = 2  │ (TYPE)       [int32] = 42    │ (TYPE)       str len = 2            [string] "hi"        │
│ (2 bytes)  │ (1 byte)  +  (4 bytes)       │(1 byte)  +   (4 bytes)    +      (size based on len)     │
└────────────┴──────────────────────────────┴──────────────────────────────────────────────────────────┘


```
```go
00 02  00 00 00 00 2A  01 00 00 00 02 68 69

```



### Input
```go
DataInput{ "outer", DataInput{ int32(-1), "x" } }
```


### Wire
|  Offset | Bytes            | Size (bytes) | Field             | Description                      |
| ------: | :--------------- | :----------- | :---------------- | :------------------------------- |
|   `0–1` | `00 02`          | 2            | **count**         | Number of top-level elements = 2 |
|     `2` | `01`             | 1            | **type**          | `0x01` → string                  |
|   `3–6` | `00 00 00 05`    | 4            | **string length** | 5 bytes follow                   |
|  `7–11` | `6F 75 74 65 72` | 5            | **UTF-8 data**    | `"outer"`                        |
|    `12` | `03`             | 1            | **type**          | `0x03` → nested DataInput        |
| `13–14` | `00 02`          | 2            | **nested count**  | 2 elements inside nested array   |
|    `15` | `00`             | 1            | **type**          | `0x00` → int32                   |
| `16–19` | `FF FF FF FF`    | 4            | **int32 value**   | -1 (two’s complement)            |
|    `20` | `01`             | 1            | **type**          | `0x01` → string                  |
| `21–24` | `00 00 00 01`    | 4            | **string length** | 1 byte follows                   |
|    `25` | `78`             | 1            | **UTF-8 data**    | `"x"`                            |

```Go
00 02 01 00 00 00 05 6F 75 74 65 72 03 00 02 00 FF FF FF FF 01 00 00 00 01 78
```



## Time Complexity
Encode: O(N)

We iterate over each element in the array once to encode it.

Decode: O(N)


We sequentially iterate over the encoded data


## Space Complexity

Encoding will have a space of complexity that is same order of magnitude as the original data




## Adding New Types

To extend the codec with additional data types:

* Define a new type in codec/types.go
Add a unique constant in the type definitions section (e.g., TypeFloat64, TypeBool).

* Update the encoder
In the encodeDataInput function, handle the new type by:

  * Writing the type tag.

  * Writing the value in the desired binary format

* Update the decoder
In the corresponding decodeDataInput function, add a case for the new type tag and read the value accordingly.

* Add tests
Include tests to verify that encoding and decoding produce identical values.
