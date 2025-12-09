# catprinter

Go library for "cat printer" style mini thermal printers (58mm width, 384 dots).

## Overview

This library implements the proprietary `0x5178` protocol used by PD01 and similar Chinese mini thermal printers (often sold as "cat printers"). These printers do NOT use ESC/POS commands. Text is rendered as bitmap images before printing.

## Features

- BLE connection via `tinygo.org/x/bluetooth`
- PD01 proprietary protocol (`0x5178` header, CRC8 checksum)
- Text printing (rendered as bitmap)
- Test pattern printing (solid black bar)
- Device scanning with printer filtering

## Installation

```bash
go get github.com/rhnvrm/catprinter
```

## Usage

### CLI Tool

```bash
# Build the CLI
go build -o catprinter ./cmd/catprinter

# Scan for nearby Bluetooth devices
./catprinter scan --duration 10s

# Scan for printers only (filters by name keywords)
./catprinter scan --printers

# Test connection to a printer
./catprinter connect --addr D1:08:04:1E:E3:B8

# Print text (default font size 60)
./catprinter print --addr D1:08:04:1E:E3:B8 --text "Hello!"

# Print text with custom font size
./catprinter print --addr D1:08:04:1E:E3:B8 --text "Hi" --size 80

# Print test pattern (black bar) - omit --text flag
./catprinter print --addr D1:08:04:1E:E3:B8
```

### Library Usage

```go
package main

import (
    "log"
    "github.com/rhnvrm/catprinter/pkg/bluetooth"
    "github.com/rhnvrm/catprinter/pkg/printer"
)

func main() {
    // Create Bluetooth connection
    conn, err := bluetooth.NewConnection()
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    // Connect to printer
    if err := conn.Connect("D1:08:04:1E:E3:B8"); err != nil {
        log.Fatal(err)
    }

    // Create PD01 printer instance
    p := printer.NewPD01Printer(conn)

    // Initialize printer
    if err := p.Initialize(); err != nil {
        log.Fatal(err)
    }

    // Print text (rendered as bitmap)
    if err := p.PrintText("Hello, World!", 60); err != nil {
        log.Fatal(err)
    }
}
```

## Protocol

The PD01 printer uses a proprietary protocol with the following structure:

```
[0x51] [0x78] [CMD] [0x00] [LEN_LO] [LEN_HI] [DATA...] [CRC8] [0xFF]
```

See [docs/pd01-protocol.md](docs/pd01-protocol.md) for complete protocol documentation.

Key characteristics:
- Service UUID: `0000ae30-0000-1000-8000-00805f9b34fb`
- Write characteristic: `0000ae01` (write-without-response)
- Notify characteristic: `0000ae02`
- Paper width: 384 dots (58mm at 200 DPI)
- Bitmap encoding: 1 bit per pixel, LSB first

## Project Structure

```
catprinter/
├── cmd/catprinter/
│   └── main.go           # CLI entry point
├── pkg/
│   ├── bluetooth/
│   │   ├── bluetooth.go  # BLE connection, io.ReadWriter
│   │   └── scan.go       # Device scanning
│   ├── cli/
│   │   └── cli.go        # CLI app and handlers
│   └── printer/
│       └── pd01.go       # PD01 protocol implementation
├── docs/
│   ├── pd01-protocol.md  # Protocol specification
│   └── apk-analysis.md   # APK reverse engineering notes
└── README.md
```

## Dependencies

- `tinygo.org/x/bluetooth` - BLE communication
- `golang.org/x/image` - Font rendering for text-to-bitmap
- `github.com/urfave/cli/v2` - CLI framework

## Font Configuration

Text printing requires a TTF font. The default path is set for NixOS:

```go
var DefaultFontPath = "/nix/store/.../DejaVuSans-Bold.ttf"
```

Modify `printer.DefaultFontPath` for other systems.

## References

- [rbaron/catprinter](https://github.com/rbaron/catprinter) - Python implementation
- [WerWolv/PythonCatPrinter](https://github.com/WerWolv/PythonCatPrinter) - Protocol reverse engineering
- [werwolv.net/blog/cat_printer](https://werwolv.net/blog/cat_printer) - Detailed writeup

## License

MIT

## Author

Rohan Verma ([@rhnvrm](https://github.com/rhnvrm))
