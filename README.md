# dev-cleaner

A fast, cross-platform CLI tool built in Go to scan for and selectively uninstall globally installed packages from popular package managers. Currently optimized for Windows.

## Features
- **Deep Directory Scanning**: Rapidly scans extensive user profile directories (`~`), system config/cache paths (`AppData`), and system-wide installations (like `Program Files` or `C:\`) without solely relying on slow CLI commands (though commands are used as fallbacks for accuracy).
- **Supports Multiple Package Managers**: 
  - `npm`
  - `pnpm`
  - `yarn`
  - `pip`
  - `conda`
- **Interactive TUI with Deduplication Insights**: Easy-to-use checkbox interface to view and select exactly what you want to remove. Displays truncated file paths so you can distinguish when a package is redundantly installed across different scopes or environments.
- **Auto-Uninstall**: Invokes the precise CLI uninstall commands to ensure caches and shim bin scripts are properly eradicated.

## Development

Prerequisites:
- [Go 1.21+](https://go.dev/)

```powershell
# Build the application
go build -o bin/dev-cleaner.exe ./cmd/cleaner

# Run the application
.\bin\dev-cleaner.exe
```

## Expanding to Other Operating Systems

The project is built around the standard Go `os` library (using `os.UserConfigDir`, `os.UserCacheDir`, `os.UserHomeDir`) which naturally maps to `~/.config`, `~/.cache`, and `~/` on Linux/macOS. 
To add specific Linux/macOS paths, simply adapt the specific scanner in `pkg/scanners/{manager}/{manager}.go` using `runtime.GOOS`.
