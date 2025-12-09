{
  description = "thermal-printer-go development environment";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            # Go development
            go
            gopls
            gotools
            go-tools

            # APK analysis tools
            jadx            # Decompile APK to Java source
            apktool         # Extract APK resources
            androguard      # Python-based Android analysis

            # Bluetooth tools
            bluez           # Linux Bluetooth stack
            bluez-tools     # bluetoothctl and friends

            # Image processing (for testing bitmap conversion)
            imagemagick

            # Utilities
            unzip           # For extracting XAPK
            ripgrep         # Fast search through decompiled code
            fd              # Fast file search
            jq              # JSON processing
          ];

          shellHook = ''
            echo "thermal-printer-go development environment"
            echo ""
            echo "Available tools:"
            echo "  jadx        - Decompile APK"
            echo "  apktool     - Extract APK resources"
            echo "  bluetoothctl - Bluetooth management"
            echo "  go          - Go compiler"
            echo ""
            echo "Quick start:"
            echo "  1. Extract XAPK: unzip fun-print.apk"
            echo "  2. Decompile: jadx -d output/ app.apk"
            echo "  3. Search code: rg 'bluetooth' output/"
          '';
        };
      }
    );
}
