<p align="center">
  <img src="docs/images/logo.png?raw=true" alt="TrafficLens Logo" width="130" style="border-radius: 24px;" />
</p>

<h1 align="center">TrafficLens</h1>

<p align="center">
  <strong>Cross-platform debugging proxy, TLS interceptor, and traffic analysis studio.</strong>
</p>

<p align="center">
  <a href="https://github.com/alexandrmotologa/trafficlens/releases"><img src="https://img.shields.io/github/v/release/alexandrmotologa/trafficlens?color=0284c7&style=flat-square" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-334155?style=flat-square" alt="License"></a>
  <img src="https://img.shields.io/badge/go-1.23+-00add8?style=flat-square&logo=go" alt="Go Version">
  <img src="https://img.shields.io/badge/react-19-61dafb?style=flat-square&logo=react" alt="React 19">
</p>

<p align="center">
  <img src="docs/images/trafficlens_demo.gif?raw=true" alt="TrafficLens Interactive Demo" width="100%" />
</p>

## Overview

TrafficLens runs as a local Man-in-the-Middle (MITM) proxy on port 9090 and provides an interactive web studio on port 9091. It decrypts and inspects network traffic between client applications (iOS, Android, React, Electron, backend services) and external endpoints, with support for live request rewriting, artificial latency injection, and payload diffing.

## Interface Tour

<p align="center">
  <img src="docs/images/trafficlens_dashboard.png?raw=true" alt="Live Packet Stream & JSON Tree Inspector" width="100%" />
</p>

<p align="center"><em>Live packet stream table with color-coded HTTP methods, status codes, and side-by-side formatted JSON payload inspector.</em></p>

<p align="center">
  <img src="docs/images/trafficlens_jwt_inspector.png?raw=true" alt="JWT Claims Inspector" width="100%" />
</p>

<p align="center"><em>Dedicated JWT claims inspector decoding headers, payload fields, issuer, and expiration date status in real time.</em></p>

<p align="center">
  <img src="docs/images/trafficlens_diff.png?raw=true" alt="Side-by-Side Response Diff" width="100%" />
</p>

<p align="center"><em>Structural diff viewer highlighting header additions, removals, and JSON payload variances between two selected sessions.</em></p>

<p align="center">
  <img src="docs/images/trafficlens_rules.png?raw=true" alt="Rules & Mock Engine" width="100%" />
</p>

<p align="center"><em>Rules and Mock Engine supporting Map Local file fixtures, 500 error simulation, and CORS header injection.</em></p>

## Features

- **MITM Proxy Engine (`:9090`)**: Intercepts HTTP/1.1, HTTP/2, WebSocket, gRPC-Web, and Server-Sent Events (SSE).
- **Automated Root CA Trust**: Generates ECDSA P-256 root certificates and installs them directly into the Windows Root Store, macOS Keychain, and Linux ca-certificates.
- **1-Click System Proxy**: Configures Windows WinINet and macOS networksetup proxy settings instantly via CLI or web UI toggle.
- **Map Local & Map Remote**: Replaces remote endpoints with local disk files or redirects traffic to local staging servers.
- **SSL Passthrough**: Whitelists certificate-pinned domains to establish transparent TCP tunnels without TLS termination.
- **Upstream Proxy Chaining**: Chained forwarding through enterprise SOCKS5 or HTTP upstream proxies.
- **Rules and Mock Engine**: Matches traffic by URL regex, HTTP method, and headers to override status codes, inject mock JSON bodies, alter headers, or throttle bandwidth.
- **Live Breakpoints**: Pauses matching requests or responses to let developers inspect and modify payloads before forwarding or dropping them.
- **Inspector Studio (`:9091`)**: Virtualized packet stream, collapsible JSON tree, hex viewer, raw viewer, JWT claims decoder, and bidirectional WebSocket frame chronology.
- **Diff and Export Suite**: Compares two captured responses side by side, replays captured requests, and exports traffic to HAR 1.2, cURL, OpenAPI 3.0, or Postman Collection v2.1.
- **Single Binary**: The React 19 web interface compiles into the Go binary with zero external runtime dependencies.

## Architecture

TrafficLens consists of three core subsystems:

```
[ Client Application / Browser / Emulator ]
                    │
                    ▼  (HTTP / CONNECT)
       ┌────────────────────────┐
       │   TrafficLens Proxy    │  <--- Port 9090
       │  (TLS MITM, Decoders)  │
       └────────────┬───────────┘
                    │
       ┌────────────▼───────────┐
       │  Rules & Throttler     │  <--- Status overrides, JSON mocks, latency
       └────────────┬───────────┘
                    │
                    ▼  (Forward to Upstream)
            [ Upstream Server ]
                    │
                    ▼  (Capture & Stream)
       ┌────────────────────────┐
       │  Storage Ring Buffer   │  <--- 10,000 in-memory sessions
       └────────────┬───────────┘
                    │
                    ▼  (WebSocket Events & REST API)
       ┌────────────────────────┐
       │   React 19 Studio      │  <--- Port 9091
       │ (Inspect, Diff, Mock)  │
       └────────────────────────┘
```

1. **Proxy & Certificate Core**: Listens for HTTP requests and HTTPS `CONNECT` tunnels. Mints on-demand leaf certificates signed by the local root CA using Subject Alternative Names (SAN) matching incoming SNI hosts.
2. **Rules & Breakpoint Engine**: Evaluates incoming requests against active rules to alter headers, mock responses, or introduce artificial delay.
3. **Storage & Web Studio**: Maintains a circular buffer of up to 10,000 sessions in memory and streams events over WebSockets to the web interface.

## Quick Start

### Installation

#### From Source

Prerequisites: Go 1.23+ and Node.js 20+.

```bash
git clone https://github.com/alexandrmotologa/trafficlens.git
cd trafficlens

# Build web assets and Go binary
cd web && npm install && npm run build && cd ..
go build -o trafficlens ./cmd/trafficlens
```

### Running TrafficLens

Start the proxy on port 9090 and the web studio on port 9091:

```bash
trafficlens start
```

Custom ports and upstream proxy chaining can be specified:

```bash
trafficlens start --port 9090 --web-port 9091 --upstream-proxy socks5://127.0.0.1:1080
```

Open `http://localhost:9091` in your browser to view the web studio.

### Native System Proxy Configuration

TrafficLens can configure operating system proxy settings with a single command:

```bash
# Enable system proxy routing to TrafficLens on port 9090
trafficlens proxy enable

# Check current operating system proxy configuration
trafficlens proxy status

# Disable system proxy routing and restore original network settings
trafficlens proxy disable
```

The system proxy can also be toggled with one click from the top navigation bar inside the Web Studio.

### Installing the Root CA Certificate

To decrypt HTTPS traffic, install and trust the generated Root CA:

```bash
# Automatically install into the operating system trust store
trafficlens ca trust

# Check current trust status
trafficlens ca status

# Export the Root CA certificate to a file
trafficlens ca export --out ca.crt
```

### Configuring Client Applications

#### macOS / Linux Terminal
```bash
export HTTP_PROXY="http://127.0.0.1:9090"
export HTTPS_PROXY="http://127.0.0.1:9090"
```

#### Windows PowerShell
```powershell
$env:HTTP_PROXY = "http://127.0.0.1:9090"
$env:HTTPS_PROXY = "http://127.0.0.1:9090"
```

#### cURL
```bash
curl --proxy http://127.0.0.1:9090 https://api.github.com/users/octocat
```

#### iOS & Android Mobile Devices
1. Set the Wi-Fi proxy on your phone to your workstation IP and port `9090`.
2. Open Safari or Chrome on the mobile device and navigate to `http://traffic.lens/ca.crt`.
3. Download the certificate and trust it in the system settings.

### Web Studio Keyboard Shortcuts

| Shortcut | Action |
| --- | --- |
| `Space` | Pause or resume live stream capture |
| `Ctrl + K` / `Cmd + K` | Focus quick search filter |
| `Backspace` / `Del` | Clear captured session history |
| `Up` / `Down` | Navigate through captured sessions |
| `Escape` | Close active modal or dismiss open detail inspector |

## Documentation

- [Architecture Overview](docs/architecture.md)
- [Root CA and TLS Interception](docs/ca-certificates.md)
- [Rules Engine and Mocking](docs/rules-engine.md)

## License

MIT License. See [LICENSE](LICENSE) for details.
