// Remote OSC Client — SuperCollider Example
// Receives OSC messages from the Go client on port 7770
// Sends OSC messages back to the Go client on port 1337
// Expected format: /<network> [userid (int), paramname (string), value (float), performer (string), network (string)]

(
// SynthDef: simple oscillator controlled by OSC parameters
SynthDef(\remoteOsc, {
    arg freq = 440, amp = 0.5, pan = 0, gate = 1;
    var sig, env;

    env = EnvGen.kr(Env.asr(0.01, 1, 0.01), gate, doneAction: 2);
    sig = SinOsc.ar(freq) * amp * env;
    sig = Pan2.ar(sig, pan * 2 - 1); // convert 0-1 to -1-1
    Out.ar(0, sig);
}).add;
)

(
// OSC receiver
var network = "test";
var oscAddress = "/%".format(network);
var synths = (); // dictionary to track synths per user
var oscSender = NetAddr("127.0.0.1", 1337); // send back to Go client

// Listen for OSC messages on port 7770 (matches config.json appPort)
OSCFunc({ arg msg, time, addr, recvPort;
    var userid, param, value, performer;

    // msg format: ["/test", userid, paramname, value, performer, network]
    userid = msg[1];
    param = msg[2];
    value = msg[3];
    performer = msg[4];

    // Create or update synth per user
    if (synths[userid].isNil, {
        synths[userid] = Synth(\remoteOsc, [
            \freq, 440,
            \amp, 0,
            \pan, 0.5,
            \gate, 0
        ]);
    });

    // Route parameters
    case
    { param == "kvol" } {
        synths[userid].set(\amp, value);
    }
    { param == "kpanpos" } {
        synths[userid].set(\pan, value);
    }
    { param == "kgate" } {
        synths[userid].set(\gate, value);
    }
    { param == "kminfreq" } {
        synths[userid].set(\freq, value);
    };

    ("OSC RX: user=% param=% val=% perf=%".format(userid, param, value, performer)).postln;

    // Optional: Send a response back to other clients
    // oscSender.sendMsg(oscAddress, userid, "sc_response", 1.0, "supercollider", network);
}, oscAddress).add;

"OSC receiver started on port 7770".postln;
)

// To stop:
// OSCFunc.freeAll;
