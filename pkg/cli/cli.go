package cli

import (
	"fmt"
	"time"

	"github.com/rhnvrm/catprinter/pkg/bluetooth"
	"github.com/rhnvrm/catprinter/pkg/printer"
	"github.com/urfave/cli/v2"
)

// NewApp creates the CLI application
func NewApp() *cli.App {
	return &cli.App{
		Name:  "catprinter",
		Usage: "Mini thermal printer CLI for PD01/cat printers",
		Commands: []*cli.Command{
			{
				Name:  "scan",
				Usage: "Scan for nearby Bluetooth devices",
				Flags: []cli.Flag{
					&cli.DurationFlag{
						Name:  "duration",
						Value: 10 * time.Second,
						Usage: "Scan duration",
					},
					&cli.BoolFlag{
						Name:  "printers",
						Usage: "Only show printer devices",
					},
				},
				Action: handleScan,
			},
			{
				Name:  "connect",
				Usage: "Test connection to a printer",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "addr",
						Required: true,
						Usage:    "Bluetooth MAC address (AA:BB:CC:DD:EE:FF)",
					},
				},
				Action: handleConnect,
			},
			{
				Name:  "print",
				Usage: "Print text or test pattern",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "addr",
						Required: true,
						Usage:    "Bluetooth MAC address (AA:BB:CC:DD:EE:FF)",
					},
					&cli.StringFlag{
						Name:  "text",
						Usage: "Text to print (omit for test pattern)",
					},
					&cli.Float64Flag{
						Name:  "size",
						Value: 60,
						Usage: "Font size",
					},
				},
				Action: handlePrint,
			},
		},
	}
}

func handleScan(c *cli.Context) error {
	duration := c.Duration("duration")
	printersOnly := c.Bool("printers")

	fmt.Printf("Scanning for devices (duration: %s)...\n", duration)

	var devices []bluetooth.Device
	var err error

	if printersOnly {
		devices, err = bluetooth.ScanForPrinters(duration)
	} else {
		devices, err = bluetooth.Scan(duration)
	}

	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	if len(devices) == 0 {
		fmt.Println("No devices found")
		return nil
	}

	fmt.Printf("\nFound %d device(s):\n\n", len(devices))
	for i, device := range devices {
		fmt.Printf("%d. %s\n", i+1, device.Address.String())
		if device.Name != "" {
			fmt.Printf("   Name: %s\n", device.Name)
		}
		fmt.Printf("   RSSI: %d dBm\n", device.RSSI)
		fmt.Println()
	}

	return nil
}

func handleConnect(c *cli.Context) error {
	address := c.String("addr")

	fmt.Printf("Connecting to %s...\n", address)

	conn, err := bluetooth.NewConnection()
	if err != nil {
		return fmt.Errorf("failed to create connection: %w", err)
	}
	defer conn.Close()

	if err := conn.Connect(address); err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}

	fmt.Println("Connected successfully!")
	fmt.Println("Connection is stable. Press Ctrl+C to disconnect.")

	// Wait for interrupt
	select {}
}

func handlePrint(c *cli.Context) error {
	address := c.String("addr")
	text := c.String("text")
	fontSize := c.Float64("size")

	// Connect to printer
	conn, err := bluetooth.NewConnection()
	if err != nil {
		return fmt.Errorf("failed to create connection: %w", err)
	}
	defer conn.Close()

	fmt.Printf("Connecting to printer at %s...\n", address)
	if err := conn.Connect(address); err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}

	p := printer.NewPD01Printer(conn)

	// Initialize
	fmt.Println("Initializing printer...")
	if err := p.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize: %w", err)
	}

	if text != "" {
		// Print text
		fmt.Printf("Printing text: %q (size %.0f)...\n", text, fontSize)
		if err := p.PrintText(text, fontSize); err != nil {
			return fmt.Errorf("failed to print text: %w", err)
		}
	} else {
		// Print test pattern
		fmt.Println("Printing test pattern (black bar)...")
		rows := make([][]byte, 100)
		for i := range rows {
			row := make([]byte, 48)
			for j := range row {
				row[j] = 0xFF
			}
			rows[i] = row
		}
		if err := p.PrintBitmap(rows); err != nil {
			return fmt.Errorf("failed to print: %w", err)
		}
	}

	fmt.Println("Print completed!")
	return nil
}
