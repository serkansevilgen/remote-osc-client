# Remote OSC Client — App Examples

These examples use the same tiny synth or control flow and the same OSC protocol in every app:

- **Synth**: sine oscillator
- **Parameters**: `freq` and `amp`
- **No JavaScript**. Csound, SuperCollider, and Pure Data use built-in OSC support. Python uses a small standard-library OSC helper in the example. Max uses [CNMAT Externals objects for Max & MSP](https://cnmat.berkeley.edu/downloads) for OSC encode/decode.
- **Important behavior**: local controls do not change the synth directly. They send OSC to the Go client. The synth changes only when OSC comes back from the Go client after travelling through the Remote OSC server.

This makes the examples demonstrate the real network path instead of only local parameter changes.

## Port Direction

Default ports match the guided client setup:

```text
Local app sends controls to:
  127.0.0.1:1337   Go client clientPort

Local app receives network data from:
  127.0.0.1:7770   Go client appPort
```

Full path:

```text
Local control
  -> OSC /data [freq value] or /data [amp value]
  -> 127.0.0.1:1337
  -> Go client
  -> client injects userid, username, and network from the active profile
  -> WebSocket server
  -> Go client
  -> 127.0.0.1:7770
  -> local sine synth
```

## OSC Message Format

Local apps send only parameter data to the Go client:

```text
Address: /data
Args:    [param:string, value:float]
```

Send examples:

```text
/data ["freq", 440.0]
/data ["amp",  0.10]
```

The Go client injects the active profile identity and sends this to the server:

```text
Address: /test
Args:    [userid:int, param:string, value:float, performer:string, network:string]
```

Receive examples:

```text
/test [0, "freq", 440.0, "max", "test"]
/test [0, "amp",  0.10,  "max", "test"]
```

If your client profile uses a different network name, only the receive address changes from `/test` to `/<network>`. Do not put username or network identity in local send messages; the Go client handles that.

## Prerequisites

1. Start the Remote OSC server.
2. Create or join the `test` network.
3. Start the Go client with:

```bash
remote-osc-client
```

4. Use the guided profile setup defaults:

```text
clientPort: 1337
appPort:    7770
network:    test
```

5. Open one of the examples below.

## Csound

File: `csound/remote-osc.csd`

```bash
cd examples/csound
csound remote-osc.csd
```

Uses built-in Csound OSC opcodes:

- `schedule` creates short OSC send events at random intervals, similar to the Python example's random sleep loop.
- `OSCsend` sends randomized `freq` and `amp` values to the Go client.
- `OSClisten` receives `freq` and `amp` back from the Go client.
- The sine synth reads only the received values.

## SuperCollider

File: `supercollider/remote_osc.scd`

1. Open the file in the SuperCollider IDE.
2. Evaluate the whole file.
3. Make sure the server is booted.
4. Stop with `Cmd+Period` / `Ctrl+Period`.

Uses built-in SuperCollider OSC support:

- `NetAddr.sendMsg` sends `freq` and `amp` once per second.
- `OSCdef` receives `freq` and `amp`.
- The sine synth reads only the received values.

## Pure Data

File: `puredata/remote_osc.pd`

Open the patch in Pure Data.

No externals are required. The patch uses vanilla Pure Data objects:

- `netreceive -u -b`
- `netsend -u -b`
- `oscparse`
- `oscformat`

The left side is the receive/synth path. The right side is the send/control path.

## Max/MSP

File: `max/remote_osc.maxpat`

Open the patch in Max 8+.

Install [CNMAT Externals objects for Max & MSP](https://cnmat.berkeley.edu/downloads) first. The patch uses CNMAT OSC objects and standard Max/MSP objects:

- `udpreceive 7770 cnmat`
- `OpenSoundControl`
- `OSC-route /test`
- `udpsend 127.0.0.1 1337`
- `unpack`, `pack`, `route`
- standard MSP objects

The left side is the receive/synth path. The right side is the send/control path.

If your client profile uses a network name other than `test`, change the Max object `OSC-route /test` to match the receive address, for example `OSC-route /rehearsal`.

Turn on `ezdac~`, then change the TX `freq` and `amp` number boxes. You should hear changes only after messages return through the Remote OSC path.

## Python

File: `python/remote_osc.py`

```bash
cd examples/python
python3 remote_osc.py
```

No external Python packages are required. The script includes a tiny OSC encoder/decoder for strings, ints, and floats.

- The receive thread listens on `127.0.0.1:7770`.
- The send loop sends `/data ["freq", value]` to `127.0.0.1:1337`.
- Frequency values and sleep times are randomized so the output behaves like a small live control source.

This example does not synthesize audio. It is useful for testing OSC send/receive behavior without opening an audio application.
