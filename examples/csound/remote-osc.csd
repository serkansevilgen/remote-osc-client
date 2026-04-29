<CsoundSynthesizer>
<CsOptions>
-odac -m0d
</CsOptions>
<CsInstruments>

sr = 44100
ksmps = 64
nchnls = 2
0dbfs = 1

; Remote OSC example shared with Max, SuperCollider, and Pure Data.
; instr 3 schedules random send events. instr 4 only SENDS /data [param value]
; to the Go client.
; The sine synth in instr 2 is changed only by data RECEIVED back on port 7770.

gkFreq init 440
gkAmp  init 0

giAppPort    = 7770
giClientPort = 1337
giOscHandle OSCinit giAppPort
gSAddress = "/test"

instr 1
  ; Receive from Go client appPort.
  ; OSC format: /test [userid:int, param:string, value:float, performer:string, network:string]
  kUserID init 0
  SParam init ""
  kValue init 0
  SPerformerIn init ""
  SNetworkIn init ""

  kTrig OSClisten giOscHandle, gSAddress, "isfss", kUserID, SParam, kValue, SPerformerIn, SNetworkIn

  if kTrig == 1 then
    if strcmpk(SParam, "freq") == 0 then
      gkFreq = kValue
    elseif strcmpk(SParam, "amp") == 0 then
      gkAmp = kValue
    endif

    printf "RX user=%d param=%s value=%.3f performer=%s\n", 1, kUserID, SParam, kValue, SPerformerIn
  endif
endin

instr 2
  ; Sine synth. It only follows values received by instr 1.
  kFreq portk gkFreq, 0.02
  kAmp  portk gkAmp, 0.02
  aSig oscili kAmp, kFreq
  outs aSig, aSig
endin

instr 3
  ; Pick random values, schedule one send event, then schedule the next
  ; control event after a random interval. This mirrors the Python example's
  ; while loop with random sleep times.
  ; Because the server echoes messages to the room, the synth changes after
  ; instr 4 events travel through client -> server -> client -> instr 1.
  ; The Go client injects userid, username, and network from its profile.
  iFreq random 180, 880
  iAmp  random 0.05, 0.25
  iWait random 0.25, 2.0

  schedule 4, 0, 0.001, iFreq, iAmp
  schedule 3, iWait, 0.001
endin

instr 4
  ; One-shot OSC send event. p4=freq, p5=amp.
  iFreq = p4
  iAmp = p5

  OSCsend 1, "127.0.0.1", giClientPort, "/data", "sf", "freq", iFreq
  OSCsend 1, "127.0.0.1", giClientPort, "/data", "sf", "amp", iAmp
  printf_i "TX freq=%.3f amp=%.3f\n", 1, iFreq, iAmp
endin

</CsInstruments>
<CsScore>
i 1 0 86400
i 2 0 86400
i 3 0 0.001
</CsScore>
</CsoundSynthesizer>
