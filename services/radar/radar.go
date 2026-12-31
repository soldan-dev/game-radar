package radar

import (
	"context"
	"game-radar/models"
	"game-radar/services/audiodriver"
	"log/slog"
	"math"
	"time"
)

const (
	fl  = iota // front left | 330
	fr         // front right 30
	fc         // front center | 0
	lwe        // low frequency effects | 0 not in use
	bl         // back left (rear left) | 210
	br         // back right (rear right) | 150
	sl         // side left | 270
	sr         // side right | 90

	channelSize = 6
	// analysisWindow is the number of consecutive measurements (one per device period, usually 10 ms)
	// merged into one blip.
	analysisWindow = 2
	// noiseFloor is the intensity treated as silence (-60 dB).
	noiseFloor = 0.001
)

type AudioDriver interface {
	LoopbackDevice(ctx context.Context, device models.DeviceSpeakers, reader audiodriver.SpeakersPeaksWriter) error
}

type SpeakerChannel struct {
	Name      string
	Angle     float64
	PeakValue float32
	IsUnused  bool
}

func GetSpeakerChannelsMap71(peaks []float32) []SpeakerChannel {
	if len(peaks) < 8 {
		return nil
	}

	return []SpeakerChannel{
		{
			Name:      "front_left",
			Angle:     330,
			PeakValue: peaks[fl],
		},
		{
			Name:      "front_right",
			Angle:     30,
			PeakValue: peaks[fr],
		},
		{
			Name:      "front_center",
			Angle:     0,
			PeakValue: peaks[fc],
		},
		{
			Name:      "low_frequency_effects",
			Angle:     0,
			PeakValue: peaks[lwe],
			IsUnused:  true,
		},
		{
			Name:      "back_left",
			Angle:     210,
			PeakValue: peaks[bl],
		},
		{
			Name:      "back_right",
			Angle:     150,
			PeakValue: peaks[br],
		},
		{
			Name:      "side_left",
			Angle:     270,
			PeakValue: peaks[sl],
		},
		{
			Name:      "side_right",
			Angle:     90,
			PeakValue: peaks[sr],
		},
	}
}

type Radar struct {
	audioDriver     audiodriver.AudioDriver
	blipsChan       chan models.Blip
	intensityFilter float32
	amplifier       float64
	logger          *slog.Logger
}

func NewRadarService(audioDriver audiodriver.AudioDriver, intensityFilter float32, amplifier float64, logger *slog.Logger) *Radar {
	r := &Radar{
		audioDriver:     audioDriver,
		blipsChan:       make(chan models.Blip, channelSize),
		intensityFilter: intensityFilter,
		amplifier:       amplifier,
		logger:          logger,
	}
	return r
}

func (r *Radar) Start(ctx context.Context, device models.DeviceSpeakers) {
	peaksChan := make(chan []float32, channelSize)
	go func() {
		if err := r.audioDriver.LoopbackDeviceSpeakers(ctx, device, peaksWriter(peaksChan)); err != nil {
			r.logger.Error("audio capture stopped", "error", err)
		}
	}()

	// Process data coming from the audio driver.
	go r.processAudioData(ctx, device, peaksChan)
}

// peaksWriter passes measurements to the analysis goroutine without ever blocking audio capture.
type peaksWriter chan []float32

// Write queues a copy of peaks: the driver reuses its buffer for the next measurement.
func (w peaksWriter) Write(peaks []float32) {
	sendLatest(w, append([]float32(nil), peaks...))
}

// sendLatest sends v and, when the channel is full, discards the oldest queued value.
func sendLatest[T any](ch chan T, v T) {
	for {
		select {
		case ch <- v:
			return
		default:
		}
		select {
		case <-ch:
		default:
		}
	}
}

func (r *Radar) processAudioData(ctx context.Context, device models.DeviceSpeakers, peaksChan <-chan []float32) {
	window := make([]float32, device.Channels)
	collected := 0
	for {
		select {
		case <-ctx.Done():
			return
		case peaks := <-peaksChan:
			mergePeaks(window, peaks)
			collected++
			if collected < analysisWindow {
				continue
			}

			blip := r.calculateBlip(GetSpeakerChannelsMap71(window))
			if !blip.IsNil() {
				blip.Timestamp = time.Now().UnixMilli()
				sendLatest(r.blipsChan, blip)
			}

			clear(window)
			collected = 0
		}
	}
}

// mergePeaks keeps the loudest value of every channel, so a short sound is not averaged away.
func mergePeaks(window, peaks []float32) {
	for i := range min(len(window), len(peaks)) {
		window[i] = max(window[i], peaks[i])
	}
}

func (r *Radar) calculateBlip(channels []SpeakerChannel) models.Blip {
	var sinSum, cosSum float64

	for _, channel := range channels {
		if channel.IsUnused {
			continue
		}

		angle := (channel.Angle * math.Pi) / 180
		sinSum += math.Sin(angle) * float64(channel.PeakValue)
		cosSum += math.Cos(angle) * float64(channel.PeakValue)
	}

	// The threshold is applied by the UI after the theme gain. Cutting single channels here would hide
	// quiet sounds at any gain and pull the direction of the rest towards the loudest channel.
	intensity := math.Hypot(sinSum, cosSum) * r.amplifier
	if intensity < noiseFloor {
		return models.Blip{}
	}

	blip := models.Blip{
		Angle:     math.Atan2(sinSum, cosSum) * 180 / math.Pi,
		Intensity: intensity,
		Threshold: float64(r.intensityFilter),
	}

	blip.Angle = math.Mod(blip.Angle+360, 360)
	blip.Angle = math.Round(blip.Angle)
	if blip.Angle == 360 {
		blip.Angle = 0
	}

	r.logger.Debug("channels", "channels", channels, "blip", blip)

	return blip
}

func (r *Radar) GetBlips() <-chan models.Blip {
	return r.blipsChan
}
