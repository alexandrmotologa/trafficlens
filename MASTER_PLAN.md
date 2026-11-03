# TrafficLens: Master Implementation Plan

Cross-platform HTTP, HTTPS, WebSocket, gRPC-Web, and SSE debugging proxy with local TLS certificate management, dynamic rewrite engine, and traffic analysis studio.

---

## 1. Project Overview & Architecture

Full-stack and mobile developers require visibility into network calls exchanged between client applications and backend APIs. Existing tools present persistent friction:
- Charles Proxy requires an outdated Java runtime, costs $50 per seat, and struggles with streaming protocols.
- Proxyman costs $89 per user and is restricted to macOS.
- mitmproxy is a command-line Python utility without a persistent, unified desktop web studio.
- Installing and trusting local root CA certificates across operating systems and mobile emulators usually requires error-prone manual terminal commands.

TrafficLens provides an open-source, single-binary debugging proxy and web interface built with Go 1.23+ and React 19.

### Key Capabilities
- MITM Proxy Engine (`:9090`): Handles HTTP/1.1, HTTP/2, WebSocket, gRPC-Web, and Server-Sent Events (SSE).
- Local CA & System Trust Automation: Generates ECDSA P-256 root certificates with one-click installation into Windows Root Store, macOS Keychain, Linux ca-certificates, and provides `http://traffic.lens/ca.crt` for mobile devices.
- Dynamic Request & Response Rewriter: Matches by URL regex, HTTP method, and headers; overrides status codes; injects mock JSON responses; modifies headers; and injects simulated latency or bandwidth caps.
- Live Breakpoints: Suspends matching requests or responses, allowing developers to review and alter payloads before forwarding or dropping them.
- Virtualized Packet Stream & Inspector: Displays live streams with instant search, query param parser, formatted JSON trees, hex dumps, and WebSocket frame chronologies.
- Session Diff, cURL Replay & OpenAPI Generation: Side-by-side comparison of two captured responses, one-click replay, export to HAR 1.2, and automatic OpenAPI 3.0 schema generation.

```
+-----------------------------------------------------------------------------------+
|                                    TRAFFICLENS                                    |
+-----------------------------------------+-----------------------------------------+
                                          |
        +---------------------------------+---------------------------------+
        |                                                                   |
+-------v-------------------------+                 +-----------------------v-------+
|   MITM Proxy Core Engine (:9090)|                 |    Local CA & Trust Helper    |
|  * HTTP/1.1, HTTP/2, WebSocket  |                 |  * 1-Click Root CA Generator  |
|  * TLS Interception (SNI Match) |                 |  * Windows, Mac, Linux Stores |
|  * gRPC-Web & SSE Decoding      |                 |  * Mobile Gateway (traffic.lens)
+-------+-------------------------+                 +-----------------------+-------+
        |                                                                   |
        +---------------------------------+---------------------------------+
                                          |
                        +-----------------v-----------------+
                        |    Rules & Breakpoint Engine      |
                        |  * URL Regex / Header Matcher     |
                        |  * Dynamic Status & Body Rewrite  |
                        |  * Latency & Bandwidth Throttler  |
                        |  * Interactive Pause/Edit/Resume  |
                        +-----------------+-----------------+
                                          |
                        +-----------------v-----------------+
                        |   Payload Diff & Export Suite     |
                        |  * Side-by-Side Response Diff     |
                        |  * 1-Click Export to cURL / HAR   |
                        |  * Auto-Generate OpenAPI 3.0 Spec |
                        |  * In-Flight Request Replay       |
                        +-----------------+-----------------+
                                          |
                        +-----------------v-----------------+
                        |   Interactive Web Studio (:9091)  |
                        |  * Live Virtualized Packet Stream |
                        |  * Raw, Headers, JSON, Hex Views  |
                        |  * WebSocket & SSE Event Timeline |
                        |  * Embedded Static Assets in Go   |
                        +-----------------------------------+
```

---

## 2. Directory Layout

```
trafficlens/
├── cmd/
│   └── trafficlens/
│       └── main.go               # CLI entrypoint with start, ca trust, ca status commands
├── internal/
│   ├── certs/
│   │   ├── ca.go                 # Root CA generation (ECDSA P-256) & cert storage
│   │   ├── leaf.go               # On-demand leaf certificate minter with LRU cache
│   │   ├── trust_windows.go      # Windows Root certificate store management (certutil)
│   │   ├── trust_darwin.go       # macOS System Keychain management (security CLI)
│   │   └── trust_linux.go        # Linux ca-certificates management
│   ├── proxy/
│   │   ├── server.go             # Proxy listener, HTTP proxying, CONNECT tunnel
│   │   ├── tls.go                # Dynamic TLS handshake interception
│   │   ├── forwarder.go          # Upstream HTTP transport & response collector
│   │   ├── websocket.go          # Full-duplex WebSocket frame sniffer
│   │   ├── sse.go                # Server-Sent Events chunk parser
│   │   └── grpc_web.go           # gRPC-Web length-prefixed frame decoder
│   ├── rules/
│   │   ├── rule.go               # Rule model definitions and serialization
│   │   ├── matcher.go            # URL pattern regex, method, and header matchers
│   │   ├── rewriter.go           # Status code, header, and body modifications
│   │   ├── throttler.go          # Configurable latency and bandwidth throttling
│   │   └── breakpoint.go         # Pause, inspect, edit, resume channel engine
│   ├── storage/
│   │   ├── session.go            # Session models, timing metrics, and frame types
│   │   ├── ring_buffer.go        # Thread-safe in-memory circular buffer
│   │   ├── filter.go             # Query, search, and filtering engine
│   │   ├── har.go                # HAR 1.2 specification exporter
│   │   ├── curl.go               # Reproducible cURL command builder
│   │   ├── openapi.go            # OpenAPI 3.0 schema inference from traffic
│   │   └── replay.go             # In-flight request replayer
│   └── server/
│       ├── api.go                # REST handlers for sessions, rules, ca, diff, export
│       ├── ws_hub.go             # Real-time WebSocket event broadcaster for Web UI
│       └── static.go             # go:embed embedded React 19 web assets
├── web/
│   ├── index.html
│   ├── package.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   ├── postcss.config.js
│   └── src/
│       ├── components/
│       │   ├── Navbar.tsx             # Controls, active port indicator, CA status, modals
│       │   ├── PacketStreamTable.tsx  # Virtualized table with keyboard navigation
│       │   ├── RequestDetailView.tsx  # Tabs: Overview, Headers, Body, Raw, Hex
│       │   ├── WebSocketInspector.tsx # Real-time frame stream with opcode badges
│       │   ├── SSEInspector.tsx       # Live Server-Sent Events timeline
│       │   ├── RuleEditorModal.tsx    # Management of mock rules, overrides, throttles
│       │   ├── BreakpointModal.tsx    # Live interception and manual payload editing
│       │   ├── DiffModal.tsx          # Side-by-side structural diff viewer
│       │   ├── CAInstallerModal.tsx   # Platform setup guide and mobile portal QR
│       │   └── ExportModal.tsx        # HAR 1.2 and OpenAPI 3.0 download options
│       ├── hooks/
│       │   ├── useTrafficStream.ts    # WebSocket hook for live packet updates
│       │   └── useKeyboardShortcuts.ts
│       ├── types/
│       │   └── index.ts               # Shared TypeScript models
│       ├── App.tsx
│       └── main.tsx
├── docs/
│   ├── architecture.md
│   ├── ca-certificates.md
│   └── rules-engine.md
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

---

## 3. Implementation Tasks & Subtasks

### Task 1: Repository Foundation, Documentation & Portfolio Integration
- [x] Register `trafficlens` in `mtlg-site` and `mtlglabs-space` portfolio catalogs.
- [x] Initialize Git repository, create public GitHub repository `alexandrmotologa/trafficlens`.
- [x] Set 13 topics covering domain, protocols, architecture, and technology stack.
- [x] Write humanized `README.md`, `LICENSE` (MIT), `.gitignore`, and technical documentation in `docs/`.
- [x] Initialize `go.mod` module definition for Go 1.23+.

### Task 2: Root CA Generation & System Trust Store Integration
- [x] Implement `internal/certs/ca.go`:
  - Generate 10-year ECDSA P-256 Root CA with BasicConstraints `isCA: true`.
  - Persist Root CA private key and certificate to user configuration directory (`~/.trafficlens/ca.crt`, `~/.trafficlens/ca.key`).
- [x] Implement `internal/certs/leaf.go`:
  - On-demand leaf certificate generation for intercepted domains with Subject Alternative Name (SAN) support.
  - Thread-safe LRU cache with expiration to keep TLS handshake overhead under 1 millisecond.
- [x] Implement OS trust installers:
  - `trust_windows.go`: `certutil.exe -addstore -f "ROOT" <ca.crt>`.
  - `trust_darwin.go`: `security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain <ca.crt>`.
  - `trust_linux.go`: Copy to `/usr/local/share/ca-certificates/` and invoke `update-ca-certificates`.
  - Cross-platform check function `IsCATrusted()` and removal function `UninstallCA()`.
- [x] Unit tests verifying certificate generation, signing validation, and leaf caching.

### Task 3: MITM Proxy Engine & Protocol Decoders
- [x] Implement `internal/proxy/server.go`:
  - TCP proxy listener on port 9090.
  - Handling of plain HTTP proxy requests (`GET http://domain.com/path`).
  - Handling of HTTPS `CONNECT` tunnels with dynamic TLS interception.
  - Internal portal interceptor: requests to `http://traffic.lens/ca.crt` or `http://trafficlens.local/` directly return the Root CA certificate.
- [x] Implement `internal/proxy/forwarder.go`:
  - Upstream HTTP transport with connection pooling and configurable TLS verification.
  - Automatic decompression of gzipped, deflated, and brotli payloads for inspection, while maintaining stream integrity.
- [x] Implement `internal/proxy/websocket.go`:
  - Interception of `101 Switching Protocols` handshake.
  - Bidirectional packet sniffer capturing text, binary, ping, pong, and close frames.
- [x] Implement `internal/proxy/sse.go`:
  - Incremental chunk parsing for `text/event-stream` responses.
- [x] Implement `internal/proxy/grpc_web.go`:
  - Frame extractor for 5-byte length-prefixed gRPC-Web messages and trailer extraction.
- [x] Integration tests verifying plain HTTP forwarding, HTTPS TLS termination, and WebSocket frame capture.

### Task 4: Rules Engine, Throttler & Breakpoint System
- [x] Implement `internal/rules/matcher.go`:
  - Evaluation of URL glob and regex patterns, HTTP methods, hostnames, and request headers.
- [x] Implement `internal/rules/rewriter.go`:
  - Status code overrides (e.g. 500, 403, 429).
  - Response body substitution (custom JSON or plain text).
  - Header manipulation (injection, deletion, CORS header overrides).
  - Request parameter modifications.
- [x] Implement `internal/rules/throttler.go`:
  - Artificial latency injection before response delivery.
  - Bandwidth throttling (bytes per second cap, 3G/4G simulation presets).
- [x] Implement `internal/rules/breakpoint.go`:
  - In-flight request and response suspension.
  - Non-blocking channel signaling for manual UI modification, resume, or abort.
- [x] Unit tests for matcher evaluation, body rewriting, and latency controls.

### Task 5: Storage Ring Buffer, Exporters, Diff & Replay
- [x] Implement `internal/storage/ring_buffer.go`:
  - Thread-safe circular buffer holding up to 10,000 sessions with atomic counter and index eviction.
- [x] Implement `internal/storage/filter.go`:
  - Query filtering by method, status code range, content type, domain, and full-text search across headers and bodies.
- [x] Implement `internal/storage/har.go`:
  - Export session collections to strictly compliant HAR 1.2 JSON documents.
- [x] Implement `internal/storage/curl.go`:
  - Generate executable cURL commands escaping headers, cookies, and payloads.
- [x] Implement `internal/storage/openapi.go`:
  - Infer OpenAPI 3.0 path operations, query parameters, request schemas, and response schemas from captured sessions.
- [x] Implement `internal/storage/replay.go`:
  - Re-send captured requests directly through the proxy engine and record the resulting session.
- [x] Unit tests verifying ring buffer bounds, HAR export compliance, cURL generation, and OpenAPI inference.

### Task 6: REST API & Real-Time Event Hub
- [x] Implement `internal/server/ws_hub.go`:
  - WebSocket hub broadcasting session creation, updates, and frame events to connected web clients.
- [x] Implement `internal/server/api.go`:
  - Endpoints for session listing, session details, clear, replay, and exports.
  - Endpoints for rules CRUD operations.
  - Endpoints for breakpoint management (resume/abort).
  - Endpoints for CA certificate status, install, and download.
  - Endpoints for two-session visual diff analysis.
- [x] Unit tests for REST endpoints and WebSocket client management.

### Task 7: React 19 Web Studio
- [x] Initialize Vite + React 19 + TypeScript + Tailwind CSS application in `web/`.
- [x] Implement `PacketStreamTable`: Virtualized table displaying index, method, status badge, protocol, domain, path, mime type, size, duration, and timestamp.
- [x] Implement `RequestDetailView`: Tabbed inspector with Overview (timing waterfall), Headers, Payload (collapsible JSON tree, search, raw view, hex dump view).
- [x] Implement `WebSocketInspector` and `SSEInspector`: Real-time chronological frame viewers with opcode labels.
- [x] Implement `RuleEditorModal`: Complete modal interface to add, edit, test, and toggle rewrite and throttle rules.
- [x] Implement `BreakpointModal`: Interactive drawer for paused requests to review and edit headers and body before resuming.
- [x] Implement `DiffModal`: Side-by-side JSON and header comparison of two selected sessions.
- [x] Implement `CAInstallerModal`: Instructions for Windows, macOS, Linux, Android emulators, and mobile devices with download links.
- [x] Implement `ExportModal`: Download captured sessions as HAR 1.2 or OpenAPI 3.0 specification.
- [x] Embed compiled production frontend into Go binary via `go:embed`.

### Task 8: CLI Entrypoint, Integration & End-to-End Verification
- [x] Implement `cmd/trafficlens/main.go` supporting:
  - `trafficlens start --port 9090 --web-port 9091`
  - `trafficlens ca trust`
  - `trafficlens ca status`
  - `trafficlens ca export`
- [x] Comprehensive automated test suite validating the entire proxy pipeline under simulated loads.
- [x] Build single-binary distribution test.

---

## 4. Advanced Capabilities & Usability Enhancements

### Task 9: Map Local, Map Remote & SSL Passthrough
- [x] Implement `MapLocal` in `internal/rules/`:
  - Load local files from disk upon URL match and return with auto-detected MIME content-type.
- [x] Implement `MapRemote` in `internal/rules/`:
  - Transparently redirect matching traffic from one origin to another (e.g. production to localhost).
- [x] Implement `SSL Passthrough` in `internal/proxy/server.go`:
  - Whitelist domains (e.g. certificate pinned or telemetry services) to bypass TLS MITM decryption via pure TCP tunneling.
- [x] Unit and integration tests for Map Local, Map Remote, and SSL Passthrough.

### Task 10: Upstream Proxy Chaining (Corporate VPN & SOCKS5)
- [x] Implement `--upstream-proxy` in `internal/proxy/forwarder.go`:
  - Support chaining TrafficLens through existing HTTP, HTTPS, or SOCKS5 upstream proxies.
- [x] Add CLI flag `--upstream-proxy` in `cmd/trafficlens/main.go`.

### Task 11: Global Network Throttling & Live Breakpoint Interceptor
- [x] Implement global network profiles in `internal/rules/`:
  - Preset profiles: No Throttling, Slow 3G, Fast 3G, 4G LTE, High Latency Satellite, and Offline.
  - Endpoints `GET /api/v1/throttle` and `POST /api/v1/throttle`.
- [x] Implement live Breakpoint Drawer in `web/`:
  - Visual notification when requests pause on breakpoint.
  - In-flight editing of headers, status code, and body with "Resume" and "Drop" actions.

### Task 12: JWT Auto-Decoder & Postman Collection v2.1 Export
- [x] Implement JWT Decoder in `web/src/components/RequestDetailView.tsx`:
  - Automatic detection of JWTs in `Authorization` headers, cookies, or payloads.
  - Decoded Header and Payload inspector with expiration badge and human-readable timestamps.
- [x] Implement `internal/storage/postman.go`:
  - Strictly compliant Postman Collection v2.1.0 schema exporter.
  - Endpoint `GET /api/v1/export/postman` and download card in `ExportModal.tsx`.

### Task 13: 1-Click System Proxy & Global Keyboard Shortcuts
- [x] Implement native System Proxy controller:
  - Windows registry WinINet configuration.
  - macOS networksetup configuration.
  - CLI subcommands: `trafficlens proxy enable`, `disable`, `status`.
  - API endpoint `POST /api/v1/system-proxy/toggle`.
  - Toggle in Navbar in Web Studio.
- [x] Implement Global Keyboard Shortcuts in `web/`:
  - Space (pause/resume), Ctrl+K (search), Backspace (clear), Arrows (table navigation), Esc (close).
