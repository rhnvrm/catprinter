package bluetooth

import (
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"tinygo.org/x/bluetooth"
)

const (
	// MTU sizes from protocol analysis
	ImageMTU = 123
	TextMTU  = 83

	// Receive buffer size from APK analysis
	ReceiveBufferSize = 4096

	// Connection timeout
	ConnectTimeout = 30 * time.Second
)

var (
	ErrNotConnected     = errors.New("bluetooth: not connected")
	ErrWriteFailed      = errors.New("bluetooth: write failed")
	ErrReadFailed       = errors.New("bluetooth: read failed")
	ErrDeviceNotFound   = errors.New("bluetooth: device not found")
	ErrServiceNotFound  = errors.New("bluetooth: service not found")
	ErrCharNotFound     = errors.New("bluetooth: characteristic not found")
)

// Connection represents a Bluetooth connection to a thermal printer
// It implements io.ReadWriter for compatibility with escpos library
type Connection struct {
	adapter *bluetooth.Adapter
	device  *bluetooth.Device

	// BLE characteristics
	writeChar  bluetooth.DeviceCharacteristic
	notifyChar bluetooth.DeviceCharacteristic

	// Read buffer
	readBuf    []byte
	readMutex  sync.Mutex

	// Write mutex for thread safety
	writeMutex sync.Mutex

	// Connection state
	connected bool
	connMutex sync.RWMutex

	// MTU size for current operation
	currentMTU int
}

// NewConnection creates a new Bluetooth connection instance
func NewConnection() (*Connection, error) {
	adapter := bluetooth.DefaultAdapter
	if err := adapter.Enable(); err != nil {
		return nil, fmt.Errorf("failed to enable bluetooth adapter: %w", err)
	}

	return &Connection{
		adapter:    adapter,
		readBuf:    make([]byte, 0, ReceiveBufferSize),
		currentMTU: TextMTU, // Default to text MTU
	}, nil
}

// SetMTU sets the MTU size for subsequent writes
// Use ImageMTU for image data, TextMTU for text/commands
func (c *Connection) SetMTU(mtu int) {
	c.currentMTU = mtu
}

// IsConnected returns the connection status
func (c *Connection) IsConnected() bool {
	c.connMutex.RLock()
	defer c.connMutex.RUnlock()
	return c.connected
}

// setConnected updates the connection status
func (c *Connection) setConnected(state bool) {
	c.connMutex.Lock()
	defer c.connMutex.Unlock()
	c.connected = state
}

// Connect connects to a Bluetooth device by address
// address should be in format "AA:BB:CC:DD:EE:FF"
func (c *Connection) Connect(address string) error {
	if c.IsConnected() {
		return errors.New("already connected")
	}

	// Parse address
	fmt.Println("[DEBUG] Parsing MAC address...")
	mac, err := bluetooth.ParseMAC(address)
	if err != nil {
		return fmt.Errorf("invalid bluetooth address: %w", err)
	}
	fmt.Println("[DEBUG] MAC parsed successfully")

	// Convert MAC to Address
	addr := bluetooth.Address{
		MACAddress: bluetooth.MACAddress{
			MAC: mac,
		},
	}

	// Connect to device
	fmt.Println("[DEBUG] Calling adapter.Connect()...")
	device, err := c.adapter.Connect(addr, bluetooth.ConnectionParams{})
	if err != nil {
		return fmt.Errorf("failed to connect to device: %w", err)
	}
	fmt.Println("[DEBUG] adapter.Connect() returned successfully")
	c.device = device

	// Discover services
	fmt.Println("[DEBUG] Calling device.DiscoverServices()...")
	services, err := device.DiscoverServices(nil)
	if err != nil {
		return fmt.Errorf("failed to discover services: %w", err)
	}
	fmt.Printf("[DEBUG] DiscoverServices() found %d services\n", len(services))

	if len(services) == 0 {
		return ErrServiceNotFound
	}

	// Find PD01 service (0xae30) and characteristics (ae01=write, ae02=notify)
	var writeChar, notifyChar bluetooth.DeviceCharacteristic
	foundWrite := false
	foundNotify := false

	// Target UUIDs for PD01 printer
	targetServiceUUID := "0000ae30-0000-1000-8000-00805f9b34fb"
	writeCharUUID := "0000ae01-0000-1000-8000-00805f9b34fb"
	notifyCharUUID := "0000ae02-0000-1000-8000-00805f9b34fb"

	for i, service := range services {
		serviceUUID := service.UUID().String()
		fmt.Printf("[DEBUG] Service %d: UUID=%s\n", i, serviceUUID)

		// Only process the PD01 print service
		if serviceUUID != targetServiceUUID {
			continue
		}

		fmt.Println("[DEBUG] Found PD01 service! Discovering characteristics...")
		chars, err := service.DiscoverCharacteristics(nil)
		if err != nil {
			fmt.Printf("[DEBUG] DiscoverCharacteristics error: %v\n", err)
			continue
		}
		fmt.Printf("[DEBUG] Found %d characteristics\n", len(chars))

		for j, char := range chars {
			charUUID := char.UUID().String()
			fmt.Printf("[DEBUG] Characteristic %d: UUID=%s\n", j, charUUID)

			if charUUID == writeCharUUID {
				writeChar = char
				foundWrite = true
				fmt.Println("[DEBUG] Found write characteristic (ae01)")
			} else if charUUID == notifyCharUUID {
				notifyChar = char
				foundNotify = true
				fmt.Println("[DEBUG] Found notify characteristic (ae02)")
			}
		}
		break // Found our service, no need to check others
	}

	if !foundWrite {
		return fmt.Errorf("%w: PD01 write characteristic (ae01) not found", ErrCharNotFound)
	}

	c.writeChar = writeChar
	c.notifyChar = notifyChar
	fmt.Printf("[DEBUG] Write char: %s\n", writeChar.UUID().String())

	// Try to enable notifications if we found the notify characteristic
	if foundNotify {
		fmt.Printf("[DEBUG] Notify char: %s\n", notifyChar.UUID().String())
		fmt.Println("[DEBUG] Enabling notifications...")
		err = c.notifyChar.EnableNotifications(func(buf []byte) {
			c.readMutex.Lock()
			defer c.readMutex.Unlock()
			c.readBuf = append(c.readBuf, buf...)
		})
		if err != nil {
			fmt.Printf("[DEBUG] EnableNotifications error (ignored): %v\n", err)
		} else {
			fmt.Println("[DEBUG] Notifications enabled successfully")
		}
	} else {
		fmt.Println("[DEBUG] Notify characteristic not found, skipping notifications")
	}

	c.setConnected(true)
	fmt.Println("[DEBUG] Connection complete!")
	return nil
}

// Disconnect closes the Bluetooth connection
func (c *Connection) Disconnect() error {
	if !c.IsConnected() {
		return nil
	}

	var err error
	if c.device != nil {
		err = c.device.Disconnect()
	}

	c.setConnected(false)
	c.readBuf = c.readBuf[:0]

	return err
}

// Write implements io.Writer
// Automatically chunks data according to current MTU size
func (c *Connection) Write(p []byte) (n int, err error) {
	if !c.IsConnected() {
		return 0, ErrNotConnected
	}

	c.writeMutex.Lock()
	defer c.writeMutex.Unlock()

	// Write data in chunks of MTU size
	for offset := 0; offset < len(p); offset += c.currentMTU {
		end := offset + c.currentMTU
		if end > len(p) {
			end = len(p)
		}

		chunk := p[offset:end]
		_, err := c.writeChar.WriteWithoutResponse(chunk)
		if err != nil {
			return n, fmt.Errorf("%w: %v", ErrWriteFailed, err)
		}

		n += len(chunk)

		// Small delay between chunks to avoid overwhelming the printer
		time.Sleep(10 * time.Millisecond)
	}

	return n, nil
}

// Read implements io.Reader
// Reads from the internal buffer populated by BLE notifications
func (c *Connection) Read(p []byte) (n int, err error) {
	if !c.IsConnected() {
		return 0, ErrNotConnected
	}

	c.readMutex.Lock()
	defer c.readMutex.Unlock()

	if len(c.readBuf) == 0 {
		return 0, io.EOF
	}

	n = copy(p, c.readBuf)
	c.readBuf = c.readBuf[n:]

	return n, nil
}

// Close implements io.Closer
func (c *Connection) Close() error {
	return c.Disconnect()
}
