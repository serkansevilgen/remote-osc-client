<CsoundSynthesizer>
<CsOptions>
-odac -m0d
</CsOptions>
<CsInstruments>

sr = 44100
ksmps = 64
nchnls = 2
0dbfs = 1

; Global variables for OSC parameters
giUserid   init 0
giKvol     init 0.5
giKpan     init 0.5
giKgate    init 0
gikFreq    init 440

instr 1
  ; Listen for OSC messages on port 7770 (matches config.json appPort)
  ; Expected format: /<network> [userid:int, paramname:string, value:float, performer:string, network:string]
  kTrig, kUserid, kParam, kValue, kPerf, kNet OSClisten 7770, "/test", "ifsss"

  if kTrig == 1 then
    giUserid = kUserid

    ; Route parameters by name
    if kParam == "kvol" then
      giKvol = kValue
    elseif kParam == "kpanpos" then
      giKpan = kValue
    elseif kParam == "kgate" then
      giKgate = kValue
    elseif kParam == "kminfreq" then
      gikFreq = kValue
    endif

    printf "OSC RX: user=%d param=%s val=%.3f perf=%s\n", 1, kUserid, kParam, kValue, kPerf
  endif
endin

instr 2
  ; Simple oscillator controlled by OSC parameters
  ; giKvol = amplitude, giKpan = pan position, giKgate = on/off
  aSig oscili giKvol * giKgate, gikFreq, -1
  aL = aSig * (1 - giKpan)
  aR = aSig * giKpan
  outs aL, aR
endin

; Optional: Send OSC back to other clients via port 1337 (clientPort)
; Uncomment to enable bidirectional communication
;instr 3
;  ; Send a test message every second
;  kTrig metro 1
;  if kTrig == 1 then
;    OSCsend kTrig, "127.0.0.1", 1337, "/test", "ifsss", giUserid, "kvol", giKvol, "csound", "test"
;  endif
;endin

</CsInstruments>
<CsScore>
; Start OSC listener (runs forever)
i 1 0 86400
; Start synth (runs forever)
i 2 0 86400
; Uncomment to enable bidirectional sending:
; i 3 0 86400
</CsScore>
</CsoundSynthesizer>
