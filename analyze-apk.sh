#!/usr/bin/env bash
# Script to analyze Fun Print APK

set -e

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$PROJECT_DIR"

echo "Fun Print APK Analysis"
echo "====================="
echo ""

# Check if we need to extract the main APK
if [ ! -f "fun-print-main.apk" ]; then
    echo "[1/3] Extracting main APK from XAPK..."
    unzip -q fun-print.apk com.fun.mxw.apk
    mv com.fun.mxw.apk fun-print-main.apk
    echo "✓ Main APK extracted"
else
    echo "[1/3] Main APK already extracted"
fi

echo ""
echo "[2/3] Decompiling APK with jadx..."

# Check if jadx is available
if ! command -v jadx &> /dev/null; then
    echo "Error: jadx not found. Please run:"
    echo "  nix develop"
    echo "Then re-run this script."
    exit 1
fi

# Decompile the APK
if [ ! -d "jadx-output" ]; then
    jadx -d jadx-output fun-print-main.apk
    echo "✓ APK decompiled to jadx-output/"
else
    echo "✓ Already decompiled (jadx-output/ exists)"
fi

echo ""
echo "[3/3] Searching for Bluetooth-related code..."
echo ""

# Search for Bluetooth UUIDs
echo "Bluetooth UUIDs found:"
rg -i "00001101|0000ff01|SPP|SERIAL" jadx-output/ || echo "  (none found)"
echo ""

# Search for ESC/POS commands
echo "ESC/POS command constants:"
rg "0x1B|0x1b|ESC.*POS" jadx-output/ --max-count 10 || echo "  (none found)"
echo ""

# Search for printer-related classes
echo "Printer-related classes:"
fd -e java "print|bluetooth" jadx-output/sources/ || echo "  (none found)"
echo ""

echo "====================="
echo "Analysis complete!"
echo ""
echo "Next steps:"
echo "  1. Review docs/apk-analysis.md"
echo "  2. Explore jadx-output/sources/"
echo "  3. Look for key classes:"
echo "     - BluetoothService / BluetoothManager"
echo "     - PrinterService / PrinterManager"
echo "     - Command builders / Protocol handlers"
