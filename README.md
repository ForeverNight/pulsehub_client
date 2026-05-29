# PulseHub Client

Lightweight Go daemon that registers a host with a PulseHub server and sends periodic heartbeats (`/hosts/ping`).

Designed to run as:

- A Windows service (via NSSM or WinSW)
- A systemd service on Linux
- A regular foreground process (great for development and testing)

## Features

- Calls exactly the two endpoints you care about:
  - `POST /hosts/register`
  - `POST /hosts/ping`
- INI-style configuration (Linux `.conf` / Windows `.ini`)
- Environment variable overrides (easy for containers and quick testing)
- Automatic retries with backoff on network failures
- Clean shutdown on SIGTERM / Windows service stop
- Falls back to hostname for `host_id` when not explicitly set
- Single small static binary

## Configuration

Configuration is read from an INI file with environment variable overrides taking highest priority.

### Example `pulse.conf`

Flat INI format (no `[sections]`):

```ini
url = http://pulsehub.example.com:8080
host_id = web-prod-01
# address = 10.0.1.45     # optional
ping_interval = 30s
```

### Configuration Sources (in order, highest to lowest)

This client follows a precedence model very similar to the server
(`pulsehub/src/config/index.js`), using "pulse" instead of "pulsed":

1. `--config /path` flag (explicit override, must exist)
2. Environment variables (`PULSEHUB_*`)
3. Local config next to the executable:
   - Windows: `pulse.ini` (preferred), then `pulse.conf`
   - Linux/macOS: `pulse.conf`
4. System daemon/service location:
   - Windows: `C:\ProgramData\Pulsehub\pulse.ini`
   - Linux/macOS: `/etc/pulsehub/pulse.conf`
5. Built-in defaults

### Default System Locations (for daemon/service use)

- **Windows**: `C:\ProgramData\Pulsehub\pulse.ini`
- **Linux/macOS**: `/etc/pulsehub/pulse.conf`

## Running

### From a terminal (development / testing)

```powershell
# Windows
.\pulse.exe --config .\pulse.ini

# Linux
./pulse --config ./pulse.conf
```

Or supply everything via environment variables:

```bash
PULSEHUB_SERVER_URL=http://localhost:8080 \
PULSEHUB_HOST_ID=$(hostname) \
PULSEHUB_PING_INTERVAL=15s \
./pulse
```

### Windows Service (NSSM - recommended)

1. Place the binary at `C:\Program Files\PulseHub\pulse.exe`
2. Create config at `C:\ProgramData\PulseHub\pulse.ini`
3. Install with [NSSM](https://nssm.cc/):

```powershell
nssm install Pulse "C:\Program Files\PulseHub\pulse.exe"
nssm set PulseHubClient AppDirectory "C:\Program Files\PulseHub"
nssm set PulseHubClient Start SERVICE_AUTO_START
nssm start PulseHubClient
```

View logs with NSSM or by configuring `AppStdout` / `AppStderr`.

### Linux (systemd)

1. Copy binary to `/usr/local/bin/pulse`
2. Copy config to `/etc/pulsehub/pulse.conf`
3. Use the example unit:

```bash
sudo cp contrib/systemd/pulse.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now pulse
```

```bash
sudo journalctl -u pulse -f
```

## Development Scripts

All scripts are available both as simple wrappers at the root and as full scripts under `scripts/`.

| Script     | Windows               | Linux/macOS          | Description |
|------------|-----------------------|----------------------|-------------|
| Build      | `.\build.bat`         | `./build.sh`         | Build the binary |
| Clean      | `.\clean.bat`         | `./clean.sh`         | Remove build artifacts |
| Lint       | `.\lint.bat`          | `./lint.sh`          | Run linters (golangci-lint preferred) |
| Test       | `.\test.bat`          | `./test.sh`          | Run tests |

### Building

```powershell
# Release build (default, stripped, smallest binary)
.\build.bat

# Debug build (symbols + no compiler optimizations — best for Delve debugger)
.\build.bat debug

# Cross-compile examples
.\build.bat linux amd64
.\build.bat debug linux arm64
```

```bash
./build.sh
./build.sh debug
./build.sh windows amd64
```

**Debug vs Release builds**

- **Release** (default): Uses `-trimpath -ldflags="-s -w"`. Produces the smallest possible binary with no debug symbols. Recommended for production/distribution.
- **Debug**: Uses `-gcflags="all=-N -l"`. Keeps full symbol and DWARF debug information and disables function inlining + optimizations. This makes debugging with [Delve](https://github.com/go-delve/delve) much more pleasant (accurate stack traces, better breakpoints). Binaries are significantly larger.

You can inspect the difference in size:

```powershell
Get-ChildItem bin
```

### Linting & Testing

```powershell
.\lint.bat          # runs golangci-lint if available, falls back to go vet + gofmt
.\test.bat          # go test ./src/...
.\test.bat -Cover   # with coverage report
```

On Unix the same commands work with `./lint.sh` and `./test.sh`.

## Project Structure

```
.
├── bin/                    # Build outputs (gitignored)
├── src/
│   ├── cmd/pulsehub-client/
│   │   └── main.go
│   └── internal/
│       ├── client/
│       └── config/
├── scripts/
│   ├── build.ps1           # Rich PowerShell build script (debug/release support)
│   ├── build.sh
│   ├── clean.ps1
│   ├── clean.sh
│   ├── lint.ps1
│   ├── lint.sh
│   ├── test.ps1
│   └── test.sh
├── contrib/systemd/
├── build.bat               # Convenience wrappers
├── build.sh
├── clean.bat
├── clean.sh
├── lint.bat
├── lint.sh
├── test.bat
├── test.sh
├── pulse.conf.example
├── README.md
└── go.mod
```

## License

MIT (or whatever your org uses)
