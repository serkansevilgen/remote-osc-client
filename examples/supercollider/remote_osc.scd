// Remote OSC Client — SuperCollider Example
//
// Shared example protocol with Max, Csound, and Pure Data:
//   app -> client: /data ["freq", value]
//   app -> client: /data ["amp", value]
//   client -> app: /test [userid, param, value, performer, network]
//
// Send controls go to the Go client on clientPort 1337.
// The sine synth only changes when messages are received back from the Go
// client on appPort 7770, after travelling through the Remote OSC server.

s.waitForBoot {
    var network = "test";
    var appPort = 7770;
    var clientPort = 1337;
    var oscAddress = "/" ++ network;
    var dataAddress = "/data";
    var sender = NetAddr("127.0.0.1", clientPort);
    var synth;

    SynthDef(\remoteOscSine, {
        |freq = 440, amp = 0|
        var sig;
        sig = SinOsc.ar(Lag.kr(freq, 0.03)) * Lag.kr(amp, 0.03);
        Out.ar(0, sig ! 2);
    }).add;

    s.sync;
    synth = Synth(\remoteOscSine);

    // Receive path: Go client appPort -> SuperCollider -> sine synth.
    OSCdef(\remoteOscReceive, { |msg|
        var param = msg[2].asString;
        var value = msg[3].asFloat;
        var source = msg[4].asString;

        if (param == "freq") {
            synth.set(\freq, value);
        };
        if (param == "amp") {
            synth.set(\amp, value);
        };

        ("RX " ++ param ++ " = " ++ value ++ " from " ++ source).postln;
    }, oscAddress, recvPort: appPort);

    // Send path: SuperCollider -> Go client clientPort.
    // These values do not directly touch the synth.
    Routine({
        loop {
            var freq = rrand(220.0, 880.0);
            var amp = rrand(0.05, 0.25);
            sender.sendMsg(dataAddress, "freq", freq);
            sender.sendMsg(dataAddress, "amp", amp);
            ("TX freq = " ++ freq.round(0.01) ++ ", amp = " ++ amp.round(0.01)).postln;
            1.0.wait;
        }
    }).play;

    "Remote OSC SuperCollider example running. Stop with Cmd/Ctrl+Period.".postln;
};
