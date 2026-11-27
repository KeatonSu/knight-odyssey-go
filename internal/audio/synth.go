package audio

import (
	"encoding/binary"
	"math"
)

const SampleRate = 44100

type waveKind int

const (
	wavePulse25 waveKind = iota
	wavePulse50
	waveTriangle
	waveNoise
)

// noteFreq converts a MIDI note number (e.g. 60 = C4, 0 = rest) to Hz.
func noteFreq(midi int) float64 {
	if midi <= 0 {
		return 0
	}
	return 440.0 * math.Pow(2.0, float64(midi-69)/12.0)
}

func sampleWave(kind waveKind, phase float64, lfsr *uint32) float64 {
	p := phase - math.Floor(phase)
	switch kind {
	case wavePulse25:
		if p < 0.25 {
			return 1.0
		}
		return -1.0
	case wavePulse50:
		if p < 0.50 {
			return 1.0
		}
		return -1.0
	case waveTriangle:
		if p < 0.5 {
			return 4.0*p - 1.0
		}
		return 3.0 - 4.0*p
	case waveNoise:
		// 15-bit LFSR retro noise
		bit := ((*lfsr >> 0) ^ (*lfsr >> 1)) & 1
		*lfsr = (*lfsr >> 1) | (bit << 14)
		if (*lfsr & 1) == 1 {
			return 0.7
		}
		return -0.7
	default:
		return 0
	}
}

func encodeStereoPCM(samples []float64) []byte {
	buf := make([]byte, len(samples)*4)
	for i, s := range samples {
		if s > 0.95 {
			s = 0.95
		} else if s < -0.95 {
			s = -0.95
		}
		v := uint16(int16(s * 30000))
		binary.LittleEndian.PutUint16(buf[i*4:], v)
		binary.LittleEndian.PutUint16(buf[i*4+2:], v)
	}
	return buf
}

// synthTone generates a pitch-swept retro SFX clip.
func synthTone(kind waveKind, durSec, startHz, endHz, vol float64) []byte {
	n := int(durSec * SampleRate)
	out := make([]float64, n)
	phase := 0.0
	lfsr := uint32(0x4ACE)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		hz := startHz + (endHz-startHz)*t
		phase += hz / SampleRate
		env := 1.0 - t
		if t < 0.04 {
			env = t / 0.04
		}
		out[i] = sampleWave(kind, phase, &lfsr) * env * vol
	}
	return encodeStereoPCM(out)
}

// synthArp generates a crisp multi-note arpeggio SFX.
func synthArp(kind waveKind, notes []int, stepSec, vol float64) []byte {
	stepSamples := int(stepSec * SampleRate)
	out := make([]float64, stepSamples*len(notes))
	lfsr := uint32(0x1337)
	for ni, midi := range notes {
		hz := noteFreq(midi)
		phase := 0.0
		for i := 0; i < stepSamples; i++ {
			t := float64(i) / float64(stepSamples)
			env := 1.0 - 0.65*t
			if t < 0.05 {
				env = t / 0.05
			}
			phase += hz / SampleRate
			if hz > 0 {
				out[ni*stepSamples+i] = sampleWave(kind, phase, &lfsr) * env * vol
			}
		}
	}
	return encodeStereoPCM(out)
}

type trackSpec struct {
	bpm     float64
	lead    []int // 16th-note or 8th-note MIDI sequence
	harmony []int
	bass    []int
	drums   []int // 0=rest, 1=hihat, 2=snare, 3=kick
}

// synthTrack renders a seamless looping 4-channel original chiptune BGM.
func synthTrack(spec trackSpec) []byte {
	stepSec := (60.0 / spec.bpm) / 2.0 // eighth-note grid
	steps := len(spec.lead)
	stepSamples := int(stepSec * SampleRate)
	total := steps * stepSamples
	mix := make([]float64, total)

	lfsr := uint32(0x7ABC)
	leadPhase := 0.0
	harmPhase := 0.0
	bassPhase := 0.0

	for s := 0; s < steps; s++ {
		lHz := noteFreq(spec.lead[s])
		hHz := 0.0
		if s < len(spec.harmony) {
			hHz = noteFreq(spec.harmony[s])
		}
		bHz := 0.0
		if s < len(spec.bass) {
			bHz = noteFreq(spec.bass[s])
		}
		drum := 0
		if s < len(spec.drums) {
			drum = spec.drums[s]
		}

		for i := 0; i < stepSamples; i++ {
			t := float64(i) / float64(stepSamples)
			env := 1.0
			if t < 0.04 {
				env = t / 0.04
			} else if t > 0.78 {
				env = (1.0 - t) / 0.22
			}

			val := 0.0
			if lHz > 0 {
				leadPhase += lHz / SampleRate
				val += sampleWave(wavePulse25, leadPhase, &lfsr) * 0.22 * env
			}
			if hHz > 0 {
				harmPhase += hHz / SampleRate
				val += sampleWave(wavePulse50, harmPhase, &lfsr) * 0.13 * env
			}
			if bHz > 0 {
				bassPhase += bHz / SampleRate
				val += sampleWave(waveTriangle, bassPhase, &lfsr) * 0.28 * math.Max(0.2, 1.0-0.35*t)
			}
			switch drum {
			case 1: // hi-hat
				if t < 0.18 {
					val += sampleWave(waveNoise, 0, &lfsr) * 0.07 * (1.0 - t/0.18)
				}
			case 2: // snare
				if t < 0.35 {
					val += sampleWave(waveNoise, 0, &lfsr) * 0.14 * (1.0 - t/0.35)
				}
			case 3: // kick
				if t < 0.30 {
					khz := 130.0 * (1.0 - 0.75*(t/0.30))
					val += math.Sin(2*math.Pi*khz*t*stepSec) * 0.22 * (1.0 - t/0.30)
				}
			}
			mix[s*stepSamples+i] = val
		}
	}
	return encodeStereoPCM(mix)
}

func buildAllBGM() map[string][]byte {
	return map[string][]byte{
		// Heroic bright chiptune title theme (C major, 132 BPM)
		"title": synthTrack(trackSpec{
			bpm: 132,
			lead: []int{
				72, 0, 76, 79, 84, 0, 79, 76,
				74, 0, 77, 81, 79, 0, 76, 0,
				72, 74, 76, 79, 81, 0, 84, 83,
				79, 0, 76, 74, 72, 0, 0, 0,
			},
			harmony: []int{
				64, 0, 67, 72, 76, 0, 72, 67,
				65, 0, 69, 72, 71, 0, 67, 0,
				64, 65, 67, 72, 72, 0, 76, 74,
				71, 0, 67, 65, 64, 0, 0, 0,
			},
			bass: []int{
				48, 48, 55, 48, 48, 48, 55, 48,
				50, 50, 53, 50, 55, 55, 50, 55,
				45, 45, 52, 45, 53, 53, 57, 53,
				55, 55, 50, 55, 48, 55, 48, 0,
			},
			drums: []int{
				3, 1, 2, 1, 3, 1, 2, 1,
				3, 1, 2, 1, 3, 1, 2, 2,
				3, 1, 2, 1, 3, 1, 2, 1,
				3, 1, 2, 1, 3, 2, 3, 0,
			},
		}),

		// World 1: Emerald Meadow — sunny adventure march (G major, 142 BPM)
		"meadow": synthTrack(trackSpec{
			bpm: 142,
			lead: []int{
				79, 83, 86, 0, 83, 79, 81, 0,
				78, 81, 83, 0, 79, 0, 74, 0,
				79, 83, 86, 88, 86, 83, 81, 83,
				79, 78, 76, 78, 79, 0, 0, 0,
				84, 0, 83, 81, 79, 0, 76, 79,
				81, 83, 81, 78, 74, 0, 78, 81,
				83, 86, 88, 86, 83, 81, 79, 76,
				78, 81, 86, 81, 79, 0, 0, 0,
			},
			harmony: []int{
				71, 74, 79, 0, 74, 71, 72, 0,
				69, 72, 74, 0, 71, 0, 67, 0,
				71, 74, 79, 79, 79, 74, 72, 74,
				71, 69, 67, 69, 71, 0, 0, 0,
				76, 0, 74, 72, 71, 0, 67, 71,
				72, 74, 72, 69, 66, 0, 69, 72,
				74, 79, 79, 79, 74, 72, 71, 67,
				69, 72, 78, 72, 71, 0, 0, 0,
			},
			bass: []int{
				55, 0, 50, 0, 55, 0, 50, 0,
				50, 0, 57, 0, 55, 0, 50, 0,
				55, 0, 50, 0, 48, 0, 55, 0,
				50, 0, 54, 0, 55, 50, 55, 0,
				48, 0, 55, 0, 52, 0, 55, 0,
				50, 0, 57, 0, 50, 54, 57, 0,
				55, 0, 48, 0, 55, 0, 52, 0,
				50, 0, 57, 50, 55, 0, 50, 0,
			},
			drums: []int{
				3, 1, 2, 1, 3, 1, 2, 1,
				3, 1, 2, 1, 3, 1, 2, 1,
				3, 1, 2, 1, 3, 1, 2, 1,
				3, 1, 2, 2, 3, 1, 2, 1,
				3, 1, 2, 1, 3, 1, 2, 1,
				3, 1, 2, 1, 3, 1, 2, 2,
				3, 1, 2, 1, 3, 1, 2, 1,
				3, 1, 2, 2, 3, 0, 2, 0,
			},
		}),

		// World 2: Shadow Dungeon — atmospheric minor mystery (A minor, 126 BPM)
		"dungeon": synthTrack(trackSpec{
			bpm: 126,
			lead: []int{
				69, 0, 72, 76, 75, 0, 72, 0,
				69, 0, 68, 71, 76, 0, 0, 0,
				77, 0, 76, 72, 74, 0, 71, 69,
				68, 71, 74, 71, 69, 0, 0, 0,
			},
			harmony: []int{
				64, 0, 69, 72, 71, 0, 69, 0,
				64, 0, 64, 68, 71, 0, 0, 0,
				69, 0, 69, 64, 65, 0, 64, 60,
				64, 64, 68, 64, 64, 0, 0, 0,
			},
			bass: []int{
				45, 45, 52, 45, 45, 45, 51, 45,
				45, 45, 44, 47, 52, 47, 44, 40,
				41, 41, 45, 41, 43, 43, 47, 43,
				40, 44, 47, 52, 45, 40, 45, 0,
			},
			drums: []int{
				3, 0, 1, 1, 2, 0, 1, 0,
				3, 0, 1, 1, 2, 0, 1, 2,
				3, 0, 1, 1, 2, 0, 1, 0,
				3, 1, 2, 1, 3, 0, 0, 0,
			},
		}),

		// World 3: Sky Citadel — soaring crystalline arpeggios (F major, 148 BPM)
		"sky": synthTrack(trackSpec{
			bpm: 148,
			lead: []int{
				77, 81, 84, 89, 88, 84, 81, 0,
				79, 82, 86, 88, 86, 82, 79, 0,
				81, 84, 88, 91, 89, 86, 84, 81,
				82, 84, 86, 84, 81, 0, 77, 0,
			},
			harmony: []int{
				69, 72, 77, 81, 79, 77, 72, 0,
				70, 74, 77, 79, 77, 74, 70, 0,
				72, 76, 79, 84, 81, 77, 76, 72,
				74, 76, 79, 76, 72, 0, 69, 0,
			},
			bass: []int{
				53, 57, 60, 57, 53, 57, 60, 57,
				55, 58, 62, 58, 55, 58, 62, 58,
				57, 60, 64, 60, 53, 57, 60, 57,
				58, 60, 55, 60, 53, 60, 53, 0,
			},
			drums: []int{
				3, 1, 1, 2, 1, 1, 3, 1,
				3, 1, 1, 2, 1, 1, 2, 1,
				3, 1, 1, 2, 1, 1, 3, 1,
				3, 1, 2, 1, 3, 1, 2, 0,
			},
		}),

		// World 4: Magma Keep & Boss — driving epic fortress anthem (E minor, 160 BPM)
		"magma": synthTrack(trackSpec{
			bpm: 160,
			lead: []int{
				76, 76, 79, 76, 83, 82, 79, 76,
				74, 74, 78, 74, 81, 79, 78, 74,
				76, 79, 83, 86, 83, 79, 82, 79,
				78, 76, 75, 78, 76, 0, 71, 74,
			},
			harmony: []int{
				71, 71, 74, 71, 76, 75, 74, 71,
				69, 69, 74, 69, 74, 74, 71, 69,
				71, 74, 76, 79, 76, 74, 75, 74,
				71, 71, 71, 71, 71, 0, 67, 69,
			},
			bass: []int{
				40, 40, 40, 43, 40, 40, 47, 45,
				38, 38, 38, 42, 38, 38, 45, 42,
				40, 40, 43, 47, 40, 40, 46, 43,
				47, 47, 42, 47, 40, 47, 40, 43,
			},
			drums: []int{
				3, 1, 2, 1, 3, 3, 2, 1,
				3, 1, 2, 1, 3, 3, 2, 2,
				3, 1, 2, 1, 3, 3, 2, 1,
				3, 2, 3, 2, 3, 2, 2, 2,
			},
		}),
	}
}

func buildAllSFX() map[string][]byte {
	return map[string][]byte{
		"jump":        synthTone(wavePulse25, 0.14, 240, 620, 0.40),
		"double_jump": synthTone(wavePulse50, 0.16, 420, 920, 0.40),
		"dash":        synthTone(waveNoise, 0.13, 900, 180, 0.36),
		"spring":      synthTone(waveTriangle, 0.26, 220, 1180, 0.55),
		"coin":        synthArp(wavePulse25, []int{83, 88}, 0.065, 0.35),
		"star":        synthArp(wavePulse25, []int{72, 76, 79, 84, 88}, 0.06, 0.40),
		"stomp":       synthTone(wavePulse50, 0.11, 320, 110, 0.48),
		"shell_kick":  synthTone(wavePulse25, 0.12, 180, 540, 0.45),
		"bolt":        synthTone(wavePulse25, 0.10, 840, 260, 0.32),
		"hurt":        synthTone(waveNoise, 0.24, 340, 90, 0.45),
		"checkpoint":  synthArp(wavePulse50, []int{72, 79, 84}, 0.08, 0.38),
		"powerup":     synthArp(wavePulse25, []int{67, 71, 74, 79, 83, 86}, 0.055, 0.38),
		"boss_hit":    synthTone(waveNoise, 0.22, 420, 75, 0.52),
		"menu_move":   synthTone(wavePulse25, 0.045, 540, 620, 0.22),
		"menu_select": synthArp(wavePulse25, []int{76, 83}, 0.05, 0.28),
		"menu_back":   synthArp(wavePulse25, []int{76, 69}, 0.05, 0.26),
		"stage_clear": synthArp(wavePulse25, []int{72, 76, 79, 84, 79, 84, 88}, 0.09, 0.42),
	}
}
