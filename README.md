# Remote OSC Client (Go)

A bidirectional WebSocket-to-UDP bridge that connects local audio applications (Csound, SuperCollider, Pure Data, Max/MSP) to the Gendy Cloud OSC server for collaborative computer music performance.

```
Local App ◄── UDP ──► Go Client ◄── WebSocket ──► Server ◄── WebSocket ──► Other Clients
```

## Message Types

| Type | WS Frame | OSC Address (local) | Purpose |
|------|----------|---------------------|---------|
| **data** | Binary (raw OSC) | `/<network>` | High-frequency control params (freq, volume, pan) |
| **code** | Text (JSON) | `/code/<network>` | Code snippets (Csound schedule, SC code) |
| **text** | Text (JSON) | `/text/<network>` | Chat messages between performers |

## Requirements

- Go 1.21+
- Gendy Cloud OSC server running (see `remote-osc-server`)

## Installation

```bash
make build
```

The binary will be placed in `dist/remote-osc-client`.

## Configuration

Create a `config.json` file (or use `config_test.json` as template):

| Key | Description |
|-----|-------------|
| `serverAddress` | WebSocket server address (`ws://` or `wss://`) |
| `serverPort` | Server port (8081 for local) |
| `network` | Network name to join |
| `password` | Network password (empty for passwordless networks) |
| `username` | Name to register as (default: `"bridge"`) |
| `clientAddress` | Local UDP receive address (usually `0.0.0.0`) |
| `clientPort` | Local UDP receive port (messages from local apps) |
| `appAddress` | Target app UDP address (usually `127.0.0.1`) |
| `appPort` | Target app UDP port (messages to local app) |

Example `config.json`:

```json
{
    "serverAddress": "ws://127.0.0.1",
    "serverPort": 8081,
    "network": "test",
    "password": "test",
    "username": "bridge",
    "clientAddress": "0.0.0.0",
    "clientPort": 1337,
    "appAddress": "127.0.0.1",
    "appPort": 7770
}
```

## Running

```bash
# Using config.json by default
./dist/remote-osc-client

# Using specific config file
./dist/remote-osc-client config_test.json

# Or use argument flag
./dist/remote-osc-client --config config_test.json
```

On startup the client:
1. Opens a UDP sender to `appAddress:appPort` (messages to local app)
2. Opens a UDP listener on `clientAddress:clientPort` (messages from local app)
3. Calls `POST /register` to get a user ID and session token
4. Opens a WebSocket connection with `?network=`, `?username=`, and `?token=`
5. Forwards OSC messages bidirectionally:
   - **Server → local app**: binary OSC → UDP to `appAddress:appPort`
   - **Server → local app**: JSON code/text → OSC at `/code/<network>` or `/text/<network>` → UDP
   - **Local app → server**: OSC from `clientPort` → binary OSC or JSON → WebSocket

### Console output

```
Config: serverAddress=ws://127.0.0.1 serverPort=8081 network=test username=bridge clientAddress=0.0.0.0 clientPort=1337 appAddress=127.0.0.1 appPort=7770
UDP OSC client ready (sending to 127.0.0.1:7770)
UDP OSC listener ready on 0.0.0.0:1337
Registered as "bridge" id=0 in network "test"
Connecting to ws://127.0.0.1:8081?network=test&username=bridge&token=abc123...
Connected — network: test, forwarding /test → UDP 127.0.0.1:7770
OSC → /test [0 kvol 0.72 alice test]
UDP → WS /test [0 kpanpos 0.5 alice test]
UDP → WS /code/test [schedule i1, 0, 1, 35]
WS → UDP /text/test [ok lets move to next section]
```

## Reconnection

If the WebSocket disconnects, the client reconnects automatically:

1. Re-registers with the server (gets fresh session token)
2. Opens new WebSocket connection with new token
3. Exponential backoff: 1s → 2s → 4s → ... up to 30s maximum
4. Backoff resets to 1s on successful reconnect

## Cross-Compilation

Build for all supported platforms with a single command:

```bash
make dist
```

This produces binaries in `dist/` for:

| Platform | Architecture | Binary Name |
|----------|--------------|-------------|
| macOS (Apple Silicon) | arm64 | `remote-osc-client-darwin-arm64` |
| macOS (Intel) | amd64 | `remote-osc-client-darwin-amd64` |
| Linux | amd64 | `remote-osc-client-linux-amd64` |
| Linux | arm64 | `remote-osc-client-linux-arm64` |
| Linux (Raspberry Pi 3/4) | armv7 | `remote-osc-client-linux-armv7` |
| Linux (Raspberry Pi 1/2/Zero) | armv6 | `remote-osc-client-linux-armv6` |
| Windows | amd64 | `remote-osc-client-windows-amd64.exe` |

## App Examples

See `examples/` for ready-to-use patches in:

- **Csound** — `examples/csound/remote-osc.csd`
- **SuperCollider** — `examples/supercollider/remote_osc.scd`
- **Pure Data** — `examples/puredata/remote_osc.pd`
- **Max/MSP** — `examples/max/remote_osc.maxpat`

All examples:
- Receive data OSC on `appPort` (default `7770`)
- Can send data/code/text OSC to `clientPort` (default `1337`)

## Testing

### Unit Tests

```bash
make test
```

`make test` runs the unit tests plus fast in-process mock integration tests. The mock server validates client behavior such as registration handling, reconnects, UDP bridging, and binary/text WebSocket forwarding, but it can diverge from the real production Node.js server.

Before a release, also run a real-server compatibility check against the production server implementation.

### Manual Real-Server Compatibility Test

1. Start the Node.js server:

```bash
cd ../remote-osc-server/osc
npm start
```

2. Create a test network:

```bash
curl -X POST http://127.0.0.1:8081/networks \
  -H "Content-Type: application/json" \
  -d '{"name":"test","password":"test"}'
```

3. Run the Go client:

```bash
./dist/remote-osc-client config_test.json
```

## Dependencies

Dependencies are managed with Go modules through `go.mod` and `go.sum`. To update dependencies:

```bash
go get <package>@<version>
go mod tidy
```

### Key Dependencies

| Package | Purpose |
|---------|---------|
| `github.com/hypebeast/go-osc/osc` | OSC message encoding/decoding, UDP client/server |
| `github.com/gorilla/websocket` | WebSocket client with ping/pong support |
