package radar

import (
	"context"
	"game-radar/models"
	"game-radar/services/audiodriver"
	"log/slog"
	"math"
	"testing"
	"time"
)

// spikeDriver mimics the WASAPI driver: it reuses one buffer and emits a single loud measurement.
type spikeDriver struct {
	audiodriver.AudioDriver
	spikeAt, total int
}

func (d spikeDriver) LoopbackDeviceSpeakers(_ context.Context, device models.DeviceSpeakers, w audiodriver.SpeakersPeaksWriter) error {
	peaks := make([]float32, device.Channels)
	for i := range d.total {
		clear(peaks)
		if i == d.spikeAt {
			peaks[sr] = 0.9
		}
		w.Write(peaks)
		time.Sleep(5 * time.Millisecond)
	}
	return nil
}

func TestShortSoundIsNeverLost(t *testing.T) {
	for spikeAt := range 6 {
		r := NewRadarService(spikeDriver{spikeAt: spikeAt, total: 6}, 0.1, 1, slog.Default())
		ctx, cancel := context.WithCancel(context.Background())
		r.Start(ctx, models.DeviceSpeakers{Channels: 8})
		select {
		case blip := <-r.GetBlips():
			if blip.Angle != 90 || math.Abs(blip.Intensity-0.9) > 1e-3 || blip.Timestamp == 0 {
				t.Errorf("spike at %d: unexpected blip %+v", spikeAt, blip)
			}
		case <-time.After(time.Second):
			t.Errorf("spike at %d was lost", spikeAt)
		}
		cancel()
	}
}

func TestQuietChannelsKeepDirection(t *testing.T) {
	r := NewRadarService(nil, 0.1, 1, slog.Default())
	angle := func(scale float32) float64 {
		peaks := make([]float32, 8)
		peaks[fl], peaks[sl] = 0.75*scale, 0.4*scale
		return r.calculateBlip(GetSpeakerChannelsMap71(peaks)).Angle
	}
	near, far := angle(1), angle(0.02)
	if near != far {
		t.Errorf("direction depends on loudness: near %v, far %v", near, far)
	}
}

func TestSilenceProducesNoBlip(t *testing.T) {
	r := NewRadarService(nil, 0.1, 1, slog.Default())
	peaks := []float32{7e-5, 7e-5, 7e-5, 7e-5, 7e-5, 7e-5, 7e-5, 0}
	if blip := r.calculateBlip(GetSpeakerChannelsMap71(peaks)); !blip.IsNil() {
		t.Errorf("unexpected blip %+v", blip)
	}
}

func TestSendLatestDropsOldest(t *testing.T) {
	ch := make(chan int, 2)
	for i := range 5 {
		sendLatest(ch, i)
	}
	if a, b := <-ch, <-ch; a != 3 || b != 4 {
		t.Errorf("got %d, %d, want 3, 4", a, b)
	}
}
