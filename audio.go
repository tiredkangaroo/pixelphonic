package main

/*
#include <stdint.h>

// Forward declaration for callback
extern void AudioCallback(void *userdata, uint8_t *stream, int len);
*/
import "C"
import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"
)

type AudioPlayer struct {
	frequencies []Frequency

	deviceID         uint32
	audioSpec        sdl.AudioSpec
	phases           []float64
	mu               sync.Mutex
	currentFreqIndex int
	sampleCounter    int
	playing          bool
}

const (
	sampleRate      = 44100
	channels        = 2
	segmentDuration = 0.2 * sampleRate
	pauseDuration   = 0.1 * sampleRate
)

func (ap *AudioPlayer) Play() error {
	ap.mu.Lock()
	defer ap.mu.Unlock()

	ap.phases = make([]float64, len(ap.frequencies))
	ap.currentFreqIndex = 0
	ap.sampleCounter = 0
	ap.playing = true

	desired := &sdl.AudioSpec{
		Freq:     sampleRate,
		Format:   sdl.AUDIO_S16LSB,
		Channels: channels,
		Samples:  2048,
		Callback: sdl.AudioCallback(C.AudioCallback),
		UserData: unsafe.Pointer(ap),
	}

	var pinner runtime.Pinner
	pinner.Pin(desired)
	apec := &ap.audioSpec
	pinner.Pin(apec)
	defer pinner.Unpin()

	dev, err := sdl.OpenAudioDevice("", false, desired, nil, 0)
	if err != nil {
		return fmt.Errorf("failed to open audio device: %w", err)
	}
	ap.deviceID = uint32(dev)

	sdl.PauseAudioDevice(dev, false)

	// loop to hang until sdl finished playing
	for range time.Tick(time.Millisecond * 25) {
		if sdl.GetAudioStatus() != sdl.AUDIO_PLAYING {
			break
		}
	}

	return nil
}

func (ap *AudioPlayer) Stop() {
	ap.mu.Lock()
	defer ap.mu.Unlock()

	if ap.deviceID != 0 {
		sdl.CloseAudioDevice(sdl.AudioDeviceID(ap.deviceID))
		ap.deviceID = 0
		ap.playing = false
	}
}

//export AudioCallback
func AudioCallback(userdata unsafe.Pointer, rawstream *uint8, length C.int) {
	ap := (*AudioPlayer)(userdata)
	ap.mu.Lock()
	defer ap.mu.Unlock()

	if !ap.playing {
		stream := unsafe.Slice(rawstream, int(length))
		for i := range stream {
			stream[i] = 0
		}
		return
	}

	stream := unsafe.Slice(rawstream, int(length))

	numSamplesInStream := len(stream) / (2 * 2)

	for i := range numSamplesInStream {
		var sample float64 = 0.0

		if ap.currentFreqIndex < len(ap.frequencies) {
			if ap.sampleCounter < segmentDuration {
				freq := ap.frequencies[ap.currentFreqIndex]
				if freq != 0 {
					phaseIncrement := 2.0 * math.Pi * float64(freq) / sampleRate
					ap.phases[ap.currentFreqIndex] += phaseIncrement
					if ap.phases[ap.currentFreqIndex] > 2.0*math.Pi {
						ap.phases[ap.currentFreqIndex] -= 2.0 * math.Pi
					}
					sample = math.Sin(ap.phases[ap.currentFreqIndex])
				}
			} else if ap.sampleCounter < segmentDuration+pauseDuration {
				sample = 0.0
			} else {
				ap.currentFreqIndex++
				ap.sampleCounter = 0

				// If all frequencies have been played, stop or loop.
				if ap.currentFreqIndex >= len(ap.frequencies) {
					ap.playing = false
					ap.Stop()
					return
				}
				sample = 0.0
			}
		} else {
			sample = 0.0
			ap.playing = false
			ap.Stop()
			return
		}

		intSample := int16(sample * 30000)

		offset := i * 2 * channels // i * (bytes_per_sample * channels)
		stream[offset] = byte(intSample)
		stream[offset+1] = byte(intSample >> 8)
		stream[offset+2] = byte(intSample)      // right channel
		stream[offset+3] = byte(intSample >> 8) // right channel

		ap.sampleCounter++
	}
}
