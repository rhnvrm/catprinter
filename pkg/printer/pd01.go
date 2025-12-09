package printer

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"time"

	"github.com/rhnvrm/catprinter/pkg/bluetooth"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// PD01 Protocol Constants
// Header: 0x51 0x78 followed by command byte
const (
	PD01Header0 = 0x51
	PD01Header1 = 0x78

	// Command bytes (signed Java values converted to unsigned)
	PD01CmdGetDevState  = 0xA3 // -93 signed
	PD01CmdSetQuality   = 0xA4 // -92 signed
	PD01CmdLattice      = 0xA6 // -90 signed
	PD01CmdSetPaper     = 0xA1 // -95 signed
	PD01CmdPrintRow     = 0xA2 // -94 signed
	PD01CmdSetEnergy    = 0xAF // -81 signed
	PD01CmdApplyEnergy  = 0xBE // -66 signed
	PD01CmdFeedPaper    = 0xBD // -67 signed
	PD01CmdGetDevInfo   = 0xA8 // -88 signed

	// Paper width in dots
	PD01PrintWidth = 384 // 58mm paper at 200 DPI
	PD01BytesPerLine = 48 // 384 / 8

	// Protocol constants
	PD01Terminator = 0xFF
)

// CRC8 checksum lookup table (from catprinter reverse engineering)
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

// pd01Checksum calculates CRC8 checksum over data[start:start+length]
func pd01Checksum(data []byte, start, length int) byte {
	crc := byte(0)
	for i := start; i < start+length; i++ {
		crc = pd01ChecksumTable[(crc^data[i])&0xff]
	}
	return crc
}

// Pre-built commands
var (
	pd01CmdGetDevState = []byte{0x51, 0x78, 0xa3, 0x00, 0x01, 0x00, 0x00, 0x00, 0xff}
	pd01CmdSetQuality200DPI = []byte{0x51, 0x78, 0xa4, 0x00, 0x01, 0x00, 0x32, 0x9e, 0xff}
	pd01CmdLatticeStart = []byte{0x51, 0x78, 0xa6, 0x00, 0x0b, 0x00, 0xaa, 0x55, 0x17, 0x38, 0x44, 0x5f, 0x5f, 0x5f, 0x44, 0x38, 0x2c, 0xa1, 0xff}
	pd01CmdLatticeEnd = []byte{0x51, 0x78, 0xa6, 0x00, 0x0b, 0x00, 0xaa, 0x55, 0x17, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x17, 0x11, 0xff}
	pd01CmdSetPaper = []byte{0x51, 0x78, 0xa1, 0x00, 0x02, 0x00, 0x30, 0x00, 0xf9, 0xff}
)

// PD01Printer implements printing for PD01 thermal printers
// These printers use proprietary 0x5178 protocol, NOT ESC/POS
type PD01Printer struct {
	conn *bluetooth.Connection
}

// NewPD01Printer creates a new PD01 printer instance
func NewPD01Printer(conn *bluetooth.Connection) *PD01Printer {
	return &PD01Printer{conn: conn}
}

// pd01FeedPaper builds feed paper command
func pd01FeedPaper(lines byte) []byte {
	cmd := []byte{0x51, 0x78, 0xbd, 0x00, 0x01, 0x00, lines, 0x00, 0xff}
	cmd[7] = pd01Checksum(cmd, 6, 1)
	return cmd
}

// pd01SetEnergy builds set energy command (0x0000-0xFFFF)
func pd01SetEnergy(val uint16) []byte {
	cmd := []byte{0x51, 0x78, 0xaf, 0x00, 0x02, 0x00, byte(val >> 8), byte(val), 0x00, 0xff}
	cmd[8] = pd01Checksum(cmd, 6, 2)
	return cmd
}

// pd01ApplyEnergy builds apply energy command
func pd01ApplyEnergy() []byte {
	cmd := []byte{0x51, 0x78, 0xbe, 0x00, 0x01, 0x00, 0x01, 0x00, 0xff}
	cmd[7] = pd01Checksum(cmd, 6, 1)
	return cmd
}

// pd01PrintRow builds print row command from bitmap row
// rowData is 384 booleans (true=black, false=white)
func pd01PrintRow(rowData []bool) []byte {
	// Encode row to bytes (LSB first)
	encoded := make([]byte, PD01BytesPerLine)
	for i := 0; i < PD01PrintWidth; i++ {
		byteIdx := i / 8
		bitIdx := i % 8
		if rowData[i] {
			encoded[byteIdx] |= (1 << bitIdx)
		}
	}

	// Build command: header + cmd + len + encoded + checksum + terminator
	cmd := make([]byte, 0, 6+PD01BytesPerLine+2)
	cmd = append(cmd, 0x51, 0x78, 0xa2, 0x00, PD01BytesPerLine, 0x00)
	cmd = append(cmd, encoded...)
	cmd = append(cmd, 0x00, 0xff)
	cmd[len(cmd)-2] = pd01Checksum(cmd, 6, PD01BytesPerLine)
	return cmd
}

// pd01PrintRowBytes builds print row command from pre-encoded bytes
// encodedRow should be 48 bytes (1 bit per pixel, LSB first)
func pd01PrintRowBytes(encodedRow []byte) []byte {
	cmd := make([]byte, 0, 6+len(encodedRow)+2)
	cmd = append(cmd, 0x51, 0x78, 0xa2, 0x00, byte(len(encodedRow)), 0x00)
	cmd = append(cmd, encodedRow...)
	cmd = append(cmd, 0x00, 0xff)
	cmd[len(cmd)-2] = pd01Checksum(cmd, 6, len(encodedRow))
	return cmd
}

// Initialize sends initialization commands
func (p *PD01Printer) Initialize() error {
	// Get device state
	if _, err := p.conn.Write(pd01CmdGetDevState); err != nil {
		return fmt.Errorf("failed to get device state: %w", err)
	}
	time.Sleep(100 * time.Millisecond)

	// Set quality to 200 DPI
	if _, err := p.conn.Write(pd01CmdSetQuality200DPI); err != nil {
		return fmt.Errorf("failed to set quality: %w", err)
	}
	time.Sleep(50 * time.Millisecond)

	return nil
}

// PrintImage prints a monochrome image
// img should be an image.Image that will be converted to 1-bit bitmap
func (p *PD01Printer) PrintImage(img image.Image) error {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Scale width to print width if needed
	if width != PD01PrintWidth {
		return fmt.Errorf("image width must be %d pixels, got %d", PD01PrintWidth, width)
	}

	// Build print data
	data := make([]byte, 0, 1024*height)

	// Setup commands
	data = append(data, pd01CmdGetDevState...)
	data = append(data, pd01CmdSetQuality200DPI...)
	data = append(data, pd01SetEnergy(0xFFFF)...)
	data = append(data, pd01ApplyEnergy()...)
	data = append(data, pd01CmdLatticeStart...)

	// Convert and add each row
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		rowData := make([]bool, PD01PrintWidth)
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.At(x, y)
			gray := color.GrayModel.Convert(c).(color.Gray)
			// Threshold at 128: darker = black = true
			rowData[x-bounds.Min.X] = gray.Y < 128
		}
		data = append(data, pd01PrintRow(rowData)...)
	}

	// Finish commands
	data = append(data, pd01FeedPaper(1)...)
	data = append(data, pd01CmdSetPaper...)
	data = append(data, pd01CmdLatticeEnd...)
	data = append(data, pd01CmdGetDevState...)

	// Send data
	if _, err := p.conn.Write(data); err != nil {
		return fmt.Errorf("failed to send print data: %w", err)
	}

	return nil
}

// PrintBitmap prints raw bitmap data (already encoded as 1-bit)
// Each row should be PD01BytesPerLine (48) bytes, LSB first encoding
func (p *PD01Printer) PrintBitmap(rows [][]byte) error {
	// Build print data
	data := make([]byte, 0, 1024*len(rows))

	// Setup commands
	data = append(data, pd01CmdGetDevState...)
	data = append(data, pd01CmdSetQuality200DPI...)
	data = append(data, pd01SetEnergy(0xFFFF)...)
	data = append(data, pd01ApplyEnergy()...)
	data = append(data, pd01CmdLatticeStart...)

	// Add each row
	for _, row := range rows {
		data = append(data, pd01PrintRowBytes(row)...)
	}

	// Finish commands
	data = append(data, pd01FeedPaper(1)...)
	data = append(data, pd01CmdSetPaper...)
	data = append(data, pd01CmdLatticeEnd...)
	data = append(data, pd01CmdGetDevState...)

	// Send data
	if _, err := p.conn.Write(data); err != nil {
		return fmt.Errorf("failed to send print data: %w", err)
	}

	return nil
}

// Feed feeds paper by specified number of lines
func (p *PD01Printer) Feed(lines int) error {
	if lines > 255 {
		lines = 255
	}
	_, err := p.conn.Write(pd01FeedPaper(byte(lines)))
	return err
}

// Close closes the connection
func (p *PD01Printer) Close() error {
	return p.conn.Close()
}

// Default font path (NixOS)
var DefaultFontPath = "/nix/store/6jw4ddvxyry8xc9fiql4jr1lvdgj9j4l-dejavu-fonts-2.37/share/fonts/truetype/DejaVuSans-Bold.ttf"

// PrintText renders text to bitmap and prints it
func (p *PD01Printer) PrintText(text string, fontSize float64) error {
	// Load font
	fontData, err := os.ReadFile(DefaultFontPath)
	if err != nil {
		return fmt.Errorf("failed to load font: %w", err)
	}

	parsedFont, err := opentype.Parse(fontData)
	if err != nil {
		return fmt.Errorf("failed to parse font: %w", err)
	}

	face, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return fmt.Errorf("failed to create font face: %w", err)
	}
	defer face.Close()

	// Measure text
	drawer := &font.Drawer{Face: face}
	bounds, _ := drawer.BoundString(text)
	textWidth := (bounds.Max.X - bounds.Min.X).Ceil()
	textHeight := int(fontSize * 1.5)

	// Create image with no padding
	imgHeight := textHeight
	img := image.NewGray(image.Rect(0, 0, PD01PrintWidth, imgHeight))

	// Fill white background
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	// Draw text centered, baseline at fontSize height
	x := (PD01PrintWidth - textWidth) / 2
	y := int(fontSize)

	drawer.Dst = img
	drawer.Src = &image.Uniform{color.Black}
	drawer.Dot = fixed.P(x, y)
	drawer.DrawString(text)

	// Print the image
	return p.PrintImage(img)
}
