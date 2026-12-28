//go:build windows

package ui

// Short sounds, made when they are first played, so there are no sound
// files: a rustle of noise for a card and a few notes for the rest, like
// the sounds of acecardgames. Windows plays one sound at a time: a new one
// cuts the one before it off.

import (
	"bytes"
	"encoding/binary"
	"math"
	"math/rand/v2"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procPlaySoundW = windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")

const (
	sndAsync     = 0x0001
	sndNoDefault = 0x0002
	sndMemory    = 0x0004
	sampleRate   = 22050
)

// sound is a sound that the game makes.
type sound int

const (
	soundMove sound = iota
	soundFlip
	soundDeal
	soundUp // a card goes up to its suit
	soundRefused
	soundHint
	soundWin
	sounds
)

var (
	waves     [sounds][]byte // made once, and kept while Windows plays them
	wavesOnce sync.Once
)

// playSound makes a sound, when the options allow it.
func (a *App) playSound(s sound) {
	if !a.cfg.Sound {
		return
	}
	wavesOnce.Do(makeWaves)
	procPlaySoundW.Call(uintptr(unsafe.Pointer(&waves[s][0])), 0, sndMemory|sndAsync|sndNoDefault)
}

// stopSound cuts off the sound that plays.
func stopSound() { procPlaySoundW.Call(0, 0, 0) }

// track is a sound that is being made, as samples from -1 to 1.
type track []float64

func newTrack(seconds float64) track { return make(track, int(seconds*sampleRate)) }

// tone adds a note that dies away, like an oscillator of Web Audio with a
// gain that goes down exponentially. Triangle is a softer wave than sine.
func (t track) tone(freq, start, length float64, triangle bool, volume float64) {
	first := int(start * sampleRate)
	for i := range int(length * sampleRate) {
		if first+i >= len(t) {
			return
		}
		at := float64(i) / sampleRate
		phase := math.Mod(at*freq, 1)
		v := math.Sin(2 * math.Pi * phase)
		if triangle {
			v = 4*math.Abs(phase-0.5) - 1
		}
		t[first+i] += v * volume * math.Pow(0.001/volume, at/length)
	}
}

// noise adds a rustle that dies away.
func (t track) noise(start, length, volume float64) {
	first, n := int(start*sampleRate), int(length*sampleRate)
	for i := range n {
		if first+i < len(t) {
			t[first+i] += (rand.Float64()*2 - 1) * (1 - float64(i)/float64(n)) * volume
		}
	}
}

// wav writes the track as a WAV file of 16 bits, one channel.
func (t track) wav() []byte {
	var b bytes.Buffer
	size := uint32(len(t) * 2)
	w := func(v any) { binary.Write(&b, binary.LittleEndian, v) }
	b.WriteString("RIFF")
	w(36 + size)
	b.WriteString("WAVEfmt ")
	w(uint32(16))
	w(uint16(1)) // PCM
	w(uint16(1)) // one channel
	w(uint32(sampleRate))
	w(uint32(sampleRate * 2))
	w(uint16(2))
	w(uint16(16))
	b.WriteString("data")
	w(size)
	for _, v := range t {
		w(int16(max(-1, min(1, v)) * 32767))
	}
	return b.Bytes()
}

func makeWaves() {
	t := newTrack(0.06)
	t.noise(0, 0.06, 0.25)
	waves[soundMove] = t.wav()

	t = newTrack(0.05)
	t.noise(0, 0.04, 0.2)
	t.tone(900, 0, 0.05, true, 0.05)
	waves[soundFlip] = t.wav()

	t = newTrack(0.15)
	for i := range 3 {
		t.noise(float64(i)*0.05, 0.04, 0.2)
	}
	waves[soundDeal] = t.wav()

	t = newTrack(0.21)
	t.tone(660, 0, 0.12, true, 0.15)
	t.tone(990, 0.06, 0.15, true, 0.15)
	waves[soundUp] = t.wav()

	t = newTrack(0.15)
	t.tone(140, 0, 0.15, false, 0.05)
	waves[soundRefused] = t.wav()

	t = newTrack(0.1)
	t.tone(880, 0, 0.1, false, 0.1)
	waves[soundHint] = t.wav()

	notes := []float64{523, 659, 784, 1047, 784, 1047}
	t = newTrack(float64(len(notes)-1)*0.12 + 0.25)
	for i, f := range notes {
		t.tone(f, float64(i)*0.12, 0.25, true, 0.15)
	}
	waves[soundWin] = t.wav()
}
