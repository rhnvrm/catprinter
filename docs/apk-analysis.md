# Fun Print APK Analysis

## APK Information
- **App Name**: Fun Print
- **Package**: `com.fun.mxw`
- **Version**: 6.11.29
- **Download Source**: APKPure
- **APK Size**: 201MB (XAPK format with language packs)

## Tools Used
- jadx 1.5.0 - APK decompiler
- ripgrep - Code search
- fd - File search

## Analysis

### Bluetooth Configuration

**Service UUIDs**:
- Standard Bluetooth SPP (Serial Port Profile): `00001101-0000-1000-8000-00805F9B34FB` (typical)
- Uses Android Bluetooth Classic (ACL connection) based on code

**Connection**: Uses `com.clj.fastble` library for BLE operations

### Protocol Analysis

**Protocol Type**: **HYBRID** - Mix of standard ESC/POS and custom commands

**Command Structure**:
1. **Standard ESC/POS**: For text and basic printing
   - Uses `ESC` (0x1B) and `GS` (0x1D) prefixes
2. **Custom Commands**: `ESC ##` (0x1B 0x23 0x23) prefix for device management
   - JXIG, JXIS, RTFA, SELF commands

**Initialization Sequence**:
```
1. ESC @ (0x1B 0x40) - Initialize printer
2. Optional: ESC ## JXIG - Query device info
3. Send print commands
4. GS FF (0x1D 0x0C) - Form feed to eject paper
```

### Image Processing

**Bitmap Conversion** (from `ESCCommand.java:34-56`):
- Convert image to 1-bit bitmap (monochrome)
- Threshold: RGB > 128 = white, <= 128 = black
- Formula: `(R*30 + G*59 + B*11) / 100 > 128`
- Pack 8 pixels into each byte
- Send row by row

**Image Commands**:
1. **Standard**: `GS v 0 0` + dimensions + bitmap
2. **Compressed**: `ESC # !` + dimensions + zlib_size + compressed_bitmap (faster!)

### ESC/POS Commands Found

List of ESC/POS command constants found in `ESCCommand.java` and `PrinterCommand.java`:
- `ESC @ (0x1B 0x40)` - Initialize/Start
- `ESC a n (0x1B 0x61 n)` - Text alignment (0=left, 1=center)
- `GS v 0 0 (0x1D 0x76 0x30 0x30)` - Print raster bitmap
- `GS FF (0x1D 0x0C)` - Form feed
- `GS a 0 (0x1D 0x61 0x00)` - Get printer state

### Custom Commands Found

- `ESC ## JXIG (0x1B 0x23 0x23 0x4A 0x58 0x49 0x47)` - Query device
- `ESC ## JXIS` - Set device info
- `ESC ## RTFA (0x52 0x54 0x46 0x41)` - Reset
- `ESC ## SELF (0x53 0x45 0x4C 0x46)` - Self test

## Key Classes/Files

### Printer Core
- `com/sandu/printer/CurrentPrinter.java` - Main printer manager singleton
- `com/sandu/printer/PrinterConnection.java` - Bluetooth connection interface
- `com/sandu/printer/PrinterDevice.java` - Device model

### Commands
- `com/sandu/printer/ESCCommand.java` - ESC/POS command builder
- `com/sandu/printer/PrinterCommand.java` - Custom command builder

### Bluetooth
- `com/clj/fastble/bluetooth/BleBluetooth.java` - BLE operations (uses fastble library)
- Android system Bluetooth for Classic SPP

### Utilities
- `com/sandu/printer/ZLibUtil.java` - ZLib compression for images

## Notes

- The app uses **Kotlin** for most code
- Image compression with ZLib level 10 (maximum compression)
- Supports Bluetooth, USB, and WiFi connections (multi-modal)
- Uses coroutines for async operations
- Has auto-reconnect logic on Bluetooth disconnect
- Monitors system Bluetooth state changes

## Next Steps

1. Test basic ESC/POS commands with real printer
2. Verify Bluetooth SPP UUID
3. Implement image bitmap conversion in Go
4. Test ZLib compression for images (optional optimization)
