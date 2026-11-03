# Rules Engine and Mocking

The TrafficLens rules engine enables automated modification of network traffic without altering backend or client code. Rules can override response status codes, substitute JSON payloads, inject headers, or simulate poor network conditions.

## Rule Structure

A rule consists of a matcher and a set of actions:

```json
{
  "id": "rule-auth-500",
  "name": "Simulate Auth Service Outage",
  "enabled": true,
  "match": {
    "urlPattern": "*://api.example.com/v1/auth/*",
    "method": "POST",
    "headers": {
      "Content-Type": "application/json"
    }
  },
  "action": {
    "overrideStatus": 500,
    "overrideBody": "{\"error\":\"Internal Server Error\",\"code\":\"AUTH_UNAVAILABLE\"}",
    "setHeaders": {
      "X-Mock-Source": "TrafficLens"
    },
    "delayMs": 800
  }
}
```

## Matchers

### URL Matching
TrafficLens supports both glob wildcard syntax and regular expressions:
- Glob wildcard: `*://api.stripe.com/v1/charges*`
- Regex pattern: `^https?://.*\.domain\.com/api/(users|accounts)/.*$`

### Method Matching
Filter by standard HTTP verbs: `GET`, `POST`, `PUT`, `DELETE`, `PATCH`, `OPTIONS`, `HEAD`, or `ANY`.

### Header Matching
Inspect specific incoming request headers (e.g., verifying `Authorization` is present, or targeting specific `User-Agent` headers).

## Actions

### Status Code Override
Replaces the upstream response status code. Common test cases include:
- `500 Internal Server Error`: Verify client error boundary behavior.
- `401 Unauthorized` / `403 Forbidden`: Test token refresh and logout flows.
- `429 Too Many Requests`: Test client-side exponential backoff.

### Body Substitution
Overrides the response body with custom JSON, plain text, or binary data. Headers such as `Content-Length` are automatically recalculated.

### Header Manipulation
- `setHeaders`: Adds or updates specific headers (e.g. injecting `Access-Control-Allow-Origin: *` to diagnose CORS issues).
- `removeHeaders`: Drops specific headers from requests or responses.

### Throttling and Latency Injection
Injects simulated network delay before response delivery:
- `delayMs`: Fixed latency in milliseconds.
- `rateLimitKbps`: Artificial bandwidth cap (e.g. 50 KB/s for 3G simulation).

### Map Local
Serves local disk files directly when a request matches a given pattern:
- `mapLocalPath`: Absolute path to a file on disk (e.g. `C:\mocks\user.json` or `/etc/mock/data.xml`).
- MIME type is inferred automatically from file extension or content sniffing.
- Useful for mocking static JSON schemas or media assets during frontend development before backend implementation.

### Map Remote
Transparently rewrites and forwards requests to another host or target path:
- `mapRemoteURL`: Destination URL (e.g. `http://localhost:3000` or `https://staging.internal.net/api`).
- Preserves or transforms URL query strings and nested paths according to destination target.
- Useful for redirecting production API traffic to a local development server without altering client configuration.

### SSL Passthrough (Bypass)
Bypasses TLS termination for sensitive or certificate-pinned domains:
- In HTTP CONNECT handling, TrafficLens initiates a raw TCP tunnel without negotiating TLS.
- Upstream certificate validation and pinning remain intact between the client and server.
- Useful for banking applications, telemetry services, or Apple Push Notification connections.

## Breakpoints

Breakpoints temporarily pause matching requests or responses:
1. When a breakpoint triggers, the proxy holds the connection open and notifies the web studio.
2. The developer can inspect the complete request or response in the UI.
3. The developer can modify the URL, headers, or body.
4. Clicking "Resume" forwards the edited payload to the destination.
5. Clicking "Drop" terminates the connection with an immediate reset.
