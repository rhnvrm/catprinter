# PD01 Thermal Printer Protocol

**Date**: December 9, 2025
**Device**: PD01 Mini Thermal Printer
**MAC Address**: D1:08:04:1E:E3:B8
**Firmware**: 1.0.11

## Overview

The PD01 printer uses a proprietary BLE protocol with `0x5178` header prefix. It does NOT support standard ESC/POS commands. Text must be rendered as bitmap images.

## BLE Services

| Service UUID | Purpose |
|-------------|---------|
| `0000ae30-...` | Primary print service |
| `0000ae3a-...` | Secondary service |
| `0000af30-...` | Unknown |
| `00001800-...` | Generic Access |

### Characteristics (Service 0xae30)

| UUID | Properties | Purpose |
|------|------------|---------|
| `ae01` | Write-without-response | TX: Send commands |
| `ae02` | Notify | RX: Receive status |
| `ae03` | Write-without-response | Alternative TX |
| `ae04` | Notify | Alternative RX |
| `ae05` | Indicate | Indications |
| `ae10` | Read/Write | Configuration |

## Protocol Format

All commands follow this structure:

```
[0x51] [0x78] [CMD] [0x00] [LEN_LO] [LEN_HI] [DATA...] [CRC8] [0xFF]
```

- `0x51 0x78` - Magic header (always present)
- `CMD` - Command byte (signed in Java, converted to unsigned)
- `0x00` - Always zero
- `LEN` - Data length (16-bit little-endian)
- `DATA` - Variable payload
- `CRC8` - Checksum over data portion using lookup table
- `0xFF` - Terminator

## Commands

### Device State Query (0xA3 = -93 signed)
```
5178 a3 00 01 00 00 00 ff
```
Response: `5178a301 0300 0001 XXXX ff` where XX is status

### Device Info Query (0xA8 = -88 signed)
```
5178 a8 00 01 00 00 00 ff
```
Response contains firmware version (e.g., "1.0.11")

### Set Quality 200 DPI (0xA4 = -92 signed)
```
5178 a4 00 01 00 32 9e ff
```
Note: 0x32 = 50 decimal, 0x9e is checksum

### Set Energy (0xAF = -81 signed)
```
5178 af 00 02 00 [HIGH] [LOW] [CRC8] ff
```
Energy value 0xFFFF = maximum darkness

### Apply Energy (0xBE = -66 signed)
```
5178 be 00 01 00 01 [CRC8] ff
```

### Lattice Start (0xA6 = -90 signed)
```
5178 a6 00 0b 00 aa 55 17 38 44 5f 5f 5f 44 38 2c a1 ff
```
Must be sent before image data

### Lattice End (0xA6 = -90 signed)
```
5178 a6 00 0b 00 aa 55 17 00 00 00 00 00 00 00 17 11 ff
```
Must be sent after image data

### Print Row (0xA2 = -94 signed)
```
5178 a2 00 [LEN] 00 [BITMAP_DATA...] [CRC8] ff
```
- LEN = number of bitmap bytes (typically 48 for 384 pixels)
- BITMAP_DATA = 1 bit per pixel, LSB first
- 1 = burn (black), 0 = no burn (white)

### Feed Paper (0xBD = -67 signed)
```
5178 bd 00 01 00 [LINES] [CRC8] ff
```
LINES = number of blank lines to feed

### Set Paper (0xA1 = -95 signed)
```
5178 a1 00 02 00 30 00 f9 ff
```

## CRC8 Checksum

Uses a lookup table (polynomial unknown). Full table:

```go
var pd01ChecksumTable = []byte{
    0x00, 0x07, 0x0e, 0x09, 0x1c, 0x1b, 0x12, 0x15, 0x38, 0x3f, 0x36, 0x31, 0x24, 0x23, 0x2a, 0x2d,
    0x70, 0x77, 0x7e, 0x79, 0x6c, 0x6b, 0x62, 0x65, 0x48, 0x4f, 0x46, 0x41, 0x54, 0x53, 0x5a, 0x5d,
    0xe0, 0xe7, 0xee, 0xe9, 0xfc, 0xfb, 0xf2, 0xf5, 0xd8, 0xdf, 0xd6, 0xd1, 0xc4, 0xc3, 0xca, 0xcd,
    0x90, 0x97, 0x9e, 0x99, 0x8c, 0x8b, 0x82, 0x85, 0xa8, 0xaf, 0xa6, 0xa1, 0xb4, 0xb3, 0xba, 0xbd,
    0xc7, 0xc0, 0xc9, 0xce, 0xdb, 0xdc, 0xd5, 0xd2, 0xff, 0xf8, 0xf1, 0xf6, 0xe3, 0xe4, 0xed, 0xea,
    0xb7, 0xb0, 0xb9, 0xbe, 0xab, 0xac, 0xa5, 0xa2, 0x8f, 0x88, 0x81, 0x86, 0x93, 0x94, 0x9d, 0x9a,
    0x27, 0x20, 0x29, 0x2e, 0x3b, 0x3c, 0x35, 0x32, 0x1f, 0x18, 0x11, 0x16, 0x03, 0x04, 0x0d, 0x0a,
    0x57, 0x50, 0x59, 0x5e, 0x4b, 0x4c, 0x45, 0x42, 0x6f, 0x68, 0x61, 0x66, 0x73, 0x74, 0x7d, 0x7a,
    0x89, 0x8e, 0x87, 0x80, 0x95, 0x92, 0x9b, 0x9c, 0xb1, 0xb6, 0xbf, 0xb8, 0xad, 0xaa, 0xa3, 0xa4,
    0xf9, 0xfe, 0xf7, 0xf0, 0xe5, 0xe2, 0xeb, 0xec, 0xc1, 0xc6, 0xcf, 0xc8, 0xdd, 0xda, 0xd3, 0xd4,
    0x69, 0x6e, 0x67, 0x60, 0x75, 0x72, 0x7b, 0x7c, 0x51, 0x56, 0x5f, 0x58, 0x4d, 0x4a, 0x43, 0x44,
    0x19, 0x1e, 0x17, 0x10, 0x05, 0x02, 0x0b, 0x0c, 0x21, 0x26, 0x2f, 0x28, 0x3d, 0x3a, 0x33, 0x34,
    0x4e, 0x49, 0x40, 0x47, 0x52, 0x55, 0x5c, 0x5b, 0x76, 0x71, 0x78, 0x7f, 0x6a, 0x6d, 0x64, 0x63,
    0x3e, 0x39, 0x30, 0x37, 0x22, 0x25, 0x2c, 0x2b, 0x06, 0x01, 0x08, 0x0f, 0x1a, 0x1d, 0x14, 0x13,
    0xae, 0xa9, 0xa0, 0xa7, 0xb2, 0xb5, 0xbc, 0xbb, 0x96, 0x91, 0x98, 0x9f, 0x8a, 0x8d, 0x84, 0x83,
    0xde, 0xd9, 0xd0, 0xd7, 0xc2, 0xc5, 0xcc, 0xcb, 0xe6, 0xe1, 0xe8, 0xef, 0xfa, 0xfd, 0xf4, 0xf3,
}

func pd01Checksum(data []byte, start, length int) byte {
    crc := byte(0)
    for i := start; i < start+length; i++ {
        crc = pd01ChecksumTable[(crc^data[i])&0xff]
    }
    return crc
}
```

Go implementation available in `printer/pd01.go`.

## Print Sequence

1. Send `CMD_GET_DEV_STATE`
2. Send `CMD_SET_QUALITY_200_DPI`
3. Send `cmd_set_energy(0xFFFF)`
4. Send `cmd_apply_energy()`
5. Send `CMD_LATTICE_START`
6. For each image row: send `cmd_print_row(row_data)`
7. Send `cmd_feed_paper(25)`
8. Send `CMD_SET_PAPER` (3 times)
9. Send `CMD_LATTICE_END`
10. Send `CMD_GET_DEV_STATE`

## Bitmap Encoding

Paper width: 384 dots (58mm at 200 DPI)
Bytes per line: 48 (384 / 8)

Each byte represents 8 horizontal pixels, LSB first:
- Bit 0 = leftmost pixel of the 8
- Bit 7 = rightmost pixel of the 8
- 1 = burn paper (black)
- 0 = no burn (white)

## Response Codes

| Response | Meaning |
|----------|---------|
| `5178a301...` | State response |
| `5178a801...` | Device info |
| `5178ae0101000000ff` | Print complete |

## Notes

1. **No direct text support** - Text must be rendered to bitmap
2. **MTU** - Device supports up to 248 bytes, but BlueZ may report 23
3. **Chunk delay** - Add ~20ms delay between chunks
4. **Manufacturer ID** - 0x08d1 (2257 decimal)

## References

- [rbaron/catprinter](https://github.com/rbaron/catprinter) - Python implementation
- [WerWolv/PythonCatPrinter](https://github.com/WerWolv/PythonCatPrinter) - Protocol RE
- [werwolv.net/blog/cat_printer](https://werwolv.net/blog/cat_printer) - Detailed writeup
