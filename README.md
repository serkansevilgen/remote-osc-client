# Remote OSC Client (Go)

A bidirectional WebSocket-to-UDP bridge that connects local audio applications (Csound, SuperCollider, Pure Data, Max/MSP) to the Remote OSC server for collaborative computer music performance.

```
Local App ◄── UDP ──► Go Client ◄── WebSocket ──► Server ◄── WebSocket ──► Other Clients
```

## Message Types

| Type | WS Frame | OSC Address (local) | Purpose |
|------|----------|---------------------|---------|
| **data** | Binary (raw OSC) | app sends `/data`; app receives `/<network>` | High-frequency control params (`freq`, `amp`, etc.) |
| **code** | Text (JSON) | app sends `/code`; app receives `/code/<network>` | Code snippets (Csound schedule, SC code) |
| **text** | Text (JSON) | app sends `/text`; app receives `/text/<network>` | Chat messages between performers |

## Requirements

- Remote OSC server running (see `remote-osc-server`)
- A local OSC app such as Max/MSP, SuperCollider, Csound, Pure Data, or another OSC-capable music tool

## Installation

Download the binary for your operating system and run it from a terminal.

### macOS / Linux

1. Download the correct binary for your machine:

| System | Binary |
|--------|--------|
| macOS Apple Silicon | `remote-osc-client-darwin-arm64` |
| macOS Intel | `remote-osc-client-darwin-amd64` |
| Linux amd64 | `remote-osc-client-linux-amd64` |
| Linux arm64 | `remote-osc-client-linux-arm64` |
| Raspberry Pi 3/4 | `remote-osc-client-linux-armv7` |
| Raspberry Pi 1/2/Zero | `remote-osc-client-linux-armv6` |

2. Put it somewhere stable, for example:

```bash
mkdir -p ~/bin
mv ~/Downloads/remote-osc-client-* ~/bin/remote-osc-client
chmod +x ~/bin/remote-osc-client
```

3. Run it:

```bash
~/bin/remote-osc-client
```

Optional: add `~/bin` to your shell path so you can run `remote-osc-client` from any folder.

For zsh, usually macOS default:

```bash
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

For bash:

```bash
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

Then run:

```bash
remote-osc-client
```

### Windows

1. Download `remote-osc-client-windows-amd64.exe`.
2. Create a folder such as:

```text
C:\Users\you\remote-osc-client\
```

3. Move the `.exe` file into that folder.
4. Open PowerShell or Command Prompt.
5. Run:

```powershell
cd $HOME\remote-osc-client
.\remote-osc-client-windows-amd64.exe
```

Optional: rename the file to `remote-osc-client.exe`:

```powershell
Rename-Item .\remote-osc-client-windows-amd64.exe remote-osc-client.exe
.\remote-osc-client.exe
```

Optional: add the folder to your Windows `Path` environment variable if you want to run `remote-osc-client` from any terminal location.

## Configuration

If you start the client without a config path, it opens a guided CLI flow:

- Connect using a saved profile
- Create a new profile
- Edit a saved profile
- Load a config file manually

Profiles are stored in your home directory:

```text
~/.remote_osc/
  profiles/
    rehearsal.json
  active_profile
```

On Windows, this resolves under your user home directory, for example `C:\Users\you\.remote_osc\`.

The guided flow can create a network on the production server, register your username, save the profile, and mark it as the active profile. Network passwords are currently stored in plain JSON inside the saved profile.

### Guided Setup Fields

The setup asks for server, network, user, and local app details.

In this project, **app** means the local OSC program you are connecting to the network, such as Max/MSP, SuperCollider, Csound, Pure Data, or another OSC-capable music tool.

Typical local setup:

```text
Max / SuperCollider / Csound / Pd
  sends OSC to      127.0.0.1:1337  -> Remote OSC Client
  receives OSC from 127.0.0.1:7770  <- Remote OSC Client
```

Recommended defaults:

| Prompt | Default | Meaning |
|--------|---------|---------|
| `Server address` | `ws://127.0.0.1` | Local/LAN server while developing. Use `wss://...` for cloud. |
| `Server port` | `8081` | Local server port. Cloud usually uses `443`. |
| `Network name` | none | Shared room/network name. |
| `Network password` | none | Password for the network, if any. Stored in the profile JSON. |
| `Username` | `bridge` | Name registered with the server. |
| `Client listen address` | `0.0.0.0` | Address the Go client listens on for OSC from your local app. |
| `Client listen port` | `1337` | Port your app sends OSC to. |
| `Local app address` | `127.0.0.1` | Address of Max/SuperCollider/Csound/Pd on this machine. |
| `Local app port` | `7770` | Port your app listens on for OSC from the network. |

You can still use an explicit config file for scripts or advanced use. Create a `config.json` file (or use `config_test.json` as template):

| Key | Description |
|-----|-------------|
| `serverAddress` | WebSocket server address (`ws://` or `wss://`) |
| `serverPort` | Server port (8081 for local) |
| `network` | Network name to join |
| `password` | Network password (empty for passwordless networks) |
| `username` | Name to register as (default: `"bridge"`) |
| `clientAddress` | Go client UDP listen address for OSC from Max/SuperCollider/Csound/Pd (usually `0.0.0.0`) |
| `clientPort` | Go client UDP listen port; your local app sends OSC here |
| `appAddress` | Target app UDP address; usually `127.0.0.1` when the app runs on the same computer |
| `appPort` | Target app UDP port; Max/SuperCollider/Csound/Pd receives network OSC here |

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
# Start guided CLI flow or connect with active saved profile
remote-osc-client

# Using specific config file
remote-osc-client config_test.json

# Or use argument flag
remote-osc-client --config config_test.json
```

On startup the client:
1. Opens a UDP sender to `appAddress:appPort` (messages to Max/SuperCollider/Csound/Pd)
2. Opens a UDP listener on `clientAddress:clientPort` (messages from Max/SuperCollider/Csound/Pd)
3. Calls `POST /register` to get a user ID and session token
4. Opens a WebSocket connection with `?network=`, `?username=`, and `?token=`
5. Forwards OSC messages bidirectionally:
   - **Server → local app**: binary OSC → UDP to `appAddress:appPort`
   - **Server → local app**: JSON code/text → OSC at `/code/<network>` or `/text/<network>` → UDP
   - **Local app → server**: OSC from `clientPort` → client injects user/network identity → binary OSC or JSON → WebSocket

Local apps should not include username or network identity in outgoing control messages. Send:

```text
/data ["freq", 440.0]
/data ["amp", 0.1]
```

The client turns that into the server-facing format:

```text
/<network> [userid, "freq", 440.0, username, network]
```

### Console output

```
Config: serverAddress=ws://127.0.0.1 serverPort=8081 network=test username=bridge clientAddress=0.0.0.0 clientPort=1337 appAddress=127.0.0.1 appPort=7770
UDP OSC client ready (sending to 127.0.0.1:7770)
UDP OSC listener ready on 0.0.0.0:1337
Registered as "bridge" id=0 in network "test"
Connecting to ws://127.0.0.1:8081?network=test&username=bridge&token=abc123...
Connected — network: test, forwarding /test → UDP 127.0.0.1:7770
OSC → /test [0 freq 440 alice test]
UDP → WS /test [0 amp 0.1 bridge test]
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
- **Python** — `examples/python/remote_osc.py`

All examples:
- Use the same sine synth or control flow with `freq` and `amp` parameters.
- Send data OSC to `clientPort` (default `1337`).
- Receive data OSC on `appPort` (default `7770`).
- Route local controls through the Go client/server before changing the synth.
- Avoid JavaScript. Csound, SuperCollider, and Pure Data use built-in OSC support; Python uses standard-library OSC helpers in the example; Max uses [CNMAT Externals objects for Max & MSP](https://cnmat.berkeley.edu/downloads) (`OpenSoundControl` and `OSC-route`) for OSC encode/decode.

## Build From Source

Developers can build from source with Go 1.21+:

```bash
make build
```

The locally built binary is placed in `dist/remote-osc-client`.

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
