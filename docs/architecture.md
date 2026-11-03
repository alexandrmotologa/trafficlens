# Architecture Overview

This document details the internal design of TrafficLens, covering its proxy pipeline, protocol decoders, storage model, and communication protocols.

## Component Hierarchy

TrafficLens operates as a unified binary containing two server components:
1. **Proxy Server (`:9090`)**: Intercepts HTTP, HTTPS, WebSocket, gRPC-Web, and SSE traffic.
2. **Web Studio Server (`:9091`)**: Hosts the REST management API, broadcasts WebSocket telemetry, and serves the static React application.

```
+-------------------------------------------------------------------+
|                        Client Application                         |
+---------------------------------+---------------------------------+
                                  |
               HTTP/1.1 or CONNECT (Proxy Request)
                                  |
                                  v
+-------------------------------------------------------------------+
|                       Proxy Server (:9090)                        |
|                                                                   |
|  1. Plain HTTP Handler: forwards plain requests to upstream       |
|  2. CONNECT Tunnel Handler: hijacks TCP connection                |
|  3. TLS Interceptor: dynamically mints leaf cert matching SNI     |
|  4. Internal Router: serves http://traffic.lens/ca.crt directly   |
+---------------------------------+---------------------------------+
                                  |
                                  v
+-------------------------------------------------------------------+
|                     Rules & Throttling Engine                     |
|                                                                   |
|  * Matchers: URL glob/regex, HTTP method, request headers         |
|  * Actions: Status override, response body mock, header rewrite   |
|  * Throttler: Delay injection, bandwidth caps                     |
|  * Breakpoints: Pause in-flight request/response for editing      |
+---------------------------------+---------------------------------+
                                  |
                                  v
+-------------------------------------------------------------------+
|                         Upstream Server                           |
+---------------------------------+---------------------------------+
                                  |
                             (Response)
                                  |
                                  v
+-------------------------------------------------------------------+
|                       Storage & Telemetry                         |
|                                                                   |
|  * In-Memory Ring Buffer (10,000 session capacity)                |
|  * Real-Time WebSocket Hub (Broadcasts to connected web clients)  |
|  * HAR 1.2, cURL, and OpenAPI 3.0 Exporters                       |
+-------------------------------------------------------------------+
```

## MITM TLS Interception

When a client sends an `HTTP CONNECT host:443` request:
1. The proxy accepts the TCP connection and responds with `HTTP/1.1 200 Connection Established`.
2. The proxy initiates a TLS handshake with the client as the server.
3. During the TLS ClientHello, the proxy inspects the Server Name Indication (SNI) extension.
4. If an existing leaf certificate for the SNI domain is in the LRU cache, it is reused. If not, the certificate engine mints a new ECDSA P-256 certificate signed by the TrafficLens Root CA and caches it.
5. The decrypted client stream is parsed as an HTTP/1.1 or HTTP/2 request.
6. The request is processed by the rules engine and forwarded to the upstream server over a secure TLS connection.
7. The upstream response is recorded into the in-memory ring buffer and returned to the client.

## Protocol Decoders

### WebSocket Proxying
When an HTTP request contains `Upgrade: websocket` and receives an `HTTP/1.1 101 Switching Protocols` response:
- The proxy switches the connection from HTTP parsing to frame-level sniffing.
- It intercepts frames in both directions (client to server, server to client).
- For each frame, it records opcode (Text, Binary, Ping, Pong, Close), payload bytes, length, and timestamp.
- Recorded frames are linked to the parent HTTP session and streamed in real time to the web studio.

### Server-Sent Events (SSE)
When the upstream response contains `Content-Type: text/event-stream`:
- The proxy maintains the open stream without buffering the entire body.
- Chunks are parsed for SSE fields (`event:`, `data:`, `id:`, `retry:`).
- Individual events are emitted to the WebSocket telemetry hub.

### gRPC-Web
When `Content-Type` starts with `application/grpc-web`:
- The proxy reads 5-byte length-prefixed frames (1 byte flag + 4 bytes length in big-endian order).
- Frame payloads and gRPC trailers (`grpc-status`, `grpc-message`) are parsed and exposed in the payload inspector.

## Storage and Concurrency Model

- The storage engine uses a circular ring buffer with a default limit of 10,000 sessions.
- All operations are protected by sync.RWMutex, allowing high-throughput concurrent reads during active filtering.
- Oldest sessions are safely recycled when buffer capacity is reached.
- Telemetry events are broadcast through non-blocking Go channels to ensure proxy forwarding performance remains unaffected by slow web UI clients.
