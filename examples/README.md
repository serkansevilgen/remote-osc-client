# Remote OSC Client — App Examples

Each example communicates with the Go client via UDP on `127.0.0.1`:

- **Receive**: Go client sends to `appPort` (default `7770`)
- **Send**: Local app sends to `clientPort` (default `1337`)

Both ports are on the same machine. The Go client bridges them to the WebSocket server.

## OSC Message Format

Messages from the server follow this format:

```
Address: /<network>
Args:    [userid:int, paramname:string, value:float, performer:string, network:string]
```

Example: `/test [0, "kvol", 0.72, "alice", "test"]`

To send messages back to other clients, your app sends OSC to `127.0.0.1:1337` with the same format.

## Prerequisites

1. Start the Node.js server
2. Create a network
3. Start the Go client: `make build && ./dist/remote-osc-client config_test.json`
4. Open the example for your audio environment

---

## Csound

**File:** `csound/remote-osc.csd`

```bash
csound remote-osc.csd
```

Uses the `OSClisten` opcode (built into Csound 6+) to receive on port 7770, and `OSCsend` to send back on port 1337. Routes parameters (`kvol`, `kpanpos`, `kgate`, `kminfreq`) to global variables that control a simple oscillator.

---

## SuperCollider

**File:** `supercollider/remote_osc.scd`

1. Open the file in the SuperCollider IDE
2. Select the `SynthDef` block and press `Ctrl+Enter` / `Cmd+Enter` to compile
3. Select the `OSCFunc` block and press `Ctrl+Enter` / `Cmd+Enter` to start listening

Uses `OSCFunc` to receive messages on port 7770. Creates one synth per user ID and updates parameters in real-time.

---

## Pure Data

**File:** `puredata/remote_osc.pd`

Open in Pure Data. Requires the **mrpeach** library (`oscformat`, `routeOSC`, `unpackOSC`).

Install mrpeach:
- **macOS**: `Objects → Find externals → search "mrpeach"` (via Deken)
- **Linux**: `sudo apt install puredata-externals-mrpeach`
- **Windows**: Download from Deken or install via Pd's externals manager

The patch unpacks OSC messages and routes parameters to separate outlets.

---

## Max/MSP

**File:** `max/remote_osc.maxpat`

Open in Max 8+. Requires the **CNMAT OSC externals** (`OSC-route`).

Install CNMAT OSC:
- **macOS/Windows**: Download from https://cnmat.berkeley.edu/downloads
- Or use Max's Package Manager: `File → Show Package Manager → search "CNMAT"`

The patch receives OSC on port 7770, unpacks the arguments, and routes parameters to message boxes.

---

## Architecture

```
Local App (Csound, SC, Pd, Max)
    │
    ├── sends OSC ──► 127.0.0.1:1337 (clientPort) ──► Go client ──► WebSocket ──► Server ──► other clients
    │
    ◄── receives OSC ── 127.0.0.1:7770 (appPort) ◄── Go client ◄── WebSocket ◄── Server ◄── other clients
```
