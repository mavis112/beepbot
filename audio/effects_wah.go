package audio

import (
	"math"

	"github.com/gopxl/beep/v2"
)

const (
	wahMinFreq    = 380.0
	wahMaxFreq    = 2100.0
	wahQLow       = 3.6
	wahQHigh      = 2.2
	wahLFORate    = 1.4
	wahStartPhase = 0.15

	wahBPShare  = 1.0
	wahLPShare  = 0.16
	wahDryShare = 0.12
	wahOutGain  = 1.55
)

var wahLogFreqRatio = math.Log(wahMaxFreq / wahMinFreq)

type wahStreamer struct {
	streamer beep.Streamer
	lfoPhase float64
	ic1eq    [2]float64
	ic2eq    [2]float64
}

func applyWah(streamer beep.Streamer) beep.Streamer {
	return &wahStreamer{
		streamer: streamer,
		lfoPhase: wahStartPhase,
	}
}

func (w *wahStreamer) Stream(samples [][2]float64) (n int, ok bool) {
	n, ok = w.streamer.Stream(samples)
	const lfoStep = wahLFORate / sampleRate

	for i := range n {
		mod := 0.5 * (1.0 - math.Cos(2.0*math.Pi*w.lfoPhase))
		fc := wahMinFreq * math.Exp(mod*wahLogFreqRatio)
		q := wahQLow + (wahQHigh-wahQLow)*mod
		k := 1.0 / q

		g := math.Tan(math.Pi * fc / sampleRate)
		a1 := 1.0 / (1.0 + g*(g+k))
		a2 := g * a1
		a3 := g * a2

		for ch := range 2 {
			v0 := samples[i][ch]
			v3 := v0 - w.ic2eq[ch]
			v1 := a1*w.ic1eq[ch] + a2*v3
			v2 := w.ic2eq[ch] + a2*w.ic1eq[ch] + a3*v3

			w.ic1eq[ch] = 2.0*v1 - w.ic1eq[ch]
			w.ic2eq[ch] = 2.0*v2 - w.ic2eq[ch]

			wet := wahBPShare*v1 + wahLPShare*v2 + wahDryShare*v0
			samples[i][ch] = softClip(wet * wahOutGain)
		}

		w.lfoPhase += lfoStep
		if w.lfoPhase >= 1.0 {
			w.lfoPhase -= 1.0
		}
	}

	return n, ok
}

func (w *wahStreamer) Err() error {
	return w.streamer.Err()
}

func softClip(x float64) float64 {
	const threshold = 0.68
	const headroom = 1.0 - threshold
	if x > threshold {
		return threshold + headroom*math.Tanh((x-threshold)/headroom)
	}
	if x < -threshold {
		return -threshold - headroom*math.Tanh((-x-threshold)/headroom)
	}
	return x
}
