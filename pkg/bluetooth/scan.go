package bluetooth

import (
	"context"
	"fmt"
	"time"

	"tinygo.org/x/bluetooth"
)

// Device represents a discovered Bluetooth device
type Device struct {
	Address bluetooth.Address
	Name    string
	RSSI    int16
}

// ScanResult holds the results of a device scan
type ScanResult struct {
	Devices []Device
	Error   error
}

// Scan scans for nearby Bluetooth devices
// duration specifies how long to scan for (default: 10 seconds)
func Scan(duration time.Duration) ([]Device, error) {
	if duration == 0 {
		duration = 10 * time.Second
	}

	adapter := bluetooth.DefaultAdapter
	if err := adapter.Enable(); err != nil {
		return nil, fmt.Errorf("failed to enable bluetooth adapter: %w", err)
	}

	devices := make([]Device, 0)
	seen := make(map[string]bool)

	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	err := adapter.Scan(func(adapter *bluetooth.Adapter, result bluetooth.ScanResult) {
		// Skip duplicates
		addr := result.Address.String()
		if seen[addr] {
			return
		}
		seen[addr] = true

		devices = append(devices, Device{
			Address: result.Address,
			Name:    result.LocalName(),
			RSSI:    result.RSSI,
		})
	})

	if err != nil {
		return nil, fmt.Errorf("scan failed: %w", err)
	}

	// Wait for scan duration
	<-ctx.Done()

	// Stop scanning
	if err := adapter.StopScan(); err != nil {
		return devices, fmt.Errorf("failed to stop scan: %w", err)
	}

	return devices, nil
}

// ScanForPrinters scans specifically for thermal printer devices
// It filters devices by name containing common printer keywords
func ScanForPrinters(duration time.Duration) ([]Device, error) {
	allDevices, err := Scan(duration)
	if err != nil {
		return nil, err
	}

	// Common printer name patterns
	printerKeywords := []string{
		"GT01", "GT02", "MX02", "MX03", // From APK analysis
		"Printer", "Print", "Thermal",
		"POS", "Receipt",
	}

	printers := make([]Device, 0)
	for _, device := range allDevices {
		for _, keyword := range printerKeywords {
			if contains(device.Name, keyword) {
				printers = append(printers, device)
				break
			}
		}
	}

	return printers, nil
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	s = toLower(s)
	substr = toLower(substr)
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

// toLower converts a string to lowercase
func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		result[i] = c
	}
	return string(result)
}

// indexOf returns the index of substr in s, or -1 if not found
func indexOf(s, substr string) int {
	if len(substr) == 0 {
		return 0
	}
	if len(substr) > len(s) {
		return -1
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
