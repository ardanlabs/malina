package sd

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// makeGradient builds an SDImage filled with a deterministic RGB gradient so
// tests don't depend on the stable-diffusion library being loaded.
func makeGradient(w, h int, base byte) SDImage {
	out := SDImage{
		Width:   uint32(w),
		Height:  uint32(h),
		Channel: 3,
		Data:    make([]byte, w*h*3),
	}
	for y := range h {
		for x := range w {
			i := (y*w + x) * 3
			out.Data[i+0] = byte(x) + base
			out.Data[i+1] = byte(y) + base
			out.Data[i+2] = base
		}
	}
	return out
}

func TestSaveAVI(t *testing.T) {
	const (
		width  = 64
		height = 64
		frames = 8
		fps    = 8
	)

	imgs := make([]SDImage, frames)
	for i := range imgs {
		imgs[i] = makeGradient(width, height, byte(i*16))
	}

	path := filepath.Join(t.TempDir(), "out.avi")
	if err := SaveAVI(path, imgs, fps, 90); err != nil {
		t.Fatalf("SaveAVI: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	// AVI files begin with "RIFF<size>AVI ". This catches misuse of the
	// underlying writer (wrong header bytes, truncated output).
	if len(data) < 12 {
		t.Fatalf("file too small: %d bytes", len(data))
	}
	if got, want := string(data[0:4]), "RIFF"; got != want {
		t.Errorf("magic[0:4]: got %q, want %q", got, want)
	}
	if got, want := string(data[8:12]), "AVI "; got != want {
		t.Errorf("magic[8:12]: got %q, want %q", got, want)
	}
}

func TestDecodeVideo(t *testing.T) {
	testSetup(t)
	path := filepath.Join(t.TempDir(), "decode.avi")
	if err := SaveAVI(path, []SDImage{makeGradient(32, 16, 10), makeGradient(32, 16, 150), makeGradient(32, 16, 220)}, 8, 95); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	frames, audio, err := DecodeVideo(data, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 2 || audio.SampleRate != 0 || len(audio.Data) != 0 {
		t.Fatalf("decode: got %d frames and %+v audio, want 2 and no soundtrack", len(frames), audio)
	}
	for _, frame := range frames {
		if frame.Width != 32 || frame.Height != 16 || len(frame.Data) != 32*16*3 {
			t.Fatalf("decoded shape: got %dx%d, %d bytes", frame.Width, frame.Height, len(frame.Data))
		}
	}
	if frames[1].Data[2] < 140 || frames[1].Data[2] > 160 || frames[0].Data[2] > 20 {
		t.Fatalf("decoded colors/order: got blue %d, %d, want approximately 10, 150", frames[0].Data[2], frames[1].Data[2])
	}
	if _, _, err := DecodeVideo([]byte("invalid video"), 0, 0); err == nil {
		t.Fatal("invalid video accepted")
	}
	t.Run("soundtrack", func(t *testing.T) {
		ffmpeg, err := exec.LookPath("ffmpeg")
		if err != nil {
			t.Skip("ffmpeg not available to construct PCM AVI fixture")
		}
		output := filepath.Join(t.TempDir(), "audio.avi")
		cmd := exec.Command(ffmpeg, "-v", "error", "-i", path, "-f", "lavfi", "-i", "aevalsrc=0.25|-0.5:s=8000:d=0.375", "-c:v", "copy", "-c:a", "pcm_f32le", "-shortest", output)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("constructing audio fixture: %v: %s", err, log)
		}
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		frames, audio, err := DecodeVideo(data, 0, 2)
		if err != nil {
			t.Fatal(err)
		}
		if len(frames) != 2 || audio.SampleRate != 8000 || audio.Channels != 2 || audio.SampleCount() != 2000 {
			t.Fatalf("soundtrack: got %d frames, %d Hz, %d channels, %d samples", len(frames), audio.SampleRate, audio.Channels, audio.SampleCount())
		}
		if audio.Data[0] != .25 || audio.Data[1] != -.5 || audio.Data[len(audio.Data)-1] != -.5 {
			t.Fatalf("soundtrack copy/interleave: got %g, %g, ... %g", audio.Data[0], audio.Data[1], audio.Data[len(audio.Data)-1])
		}
	})
}

func TestVideoFrameCount(t *testing.T) {
	testSetup(t)
	model := os.Getenv("MALINA_WAN_TEST_MODEL")
	if model == "" {
		t.Skip("MALINA_WAN_TEST_MODEL not set; skipping Wan frame alignment")
	}
	if _, err := os.Stat(model); err != nil {
		t.Fatal(err)
	}
	ctx, err := NewContext(ContextParamsInit())
	if err != nil {
		t.Fatal(err)
	}
	defer FreeContext(ctx)
	params := ContextParamsInit()
	params.DiffusionModelPath = model
	for _, requested := range []int32{6, 9, 10} {
		want := map[int32]int32{6: 9, 9: 9, 10: 13}[requested]
		got, err := VideoFrameCount(ctx, &params, requested)
		if err != nil || got != want {
			t.Fatalf("frame alignment for %d: got %d, %v, want %d", requested, got, err, want)
		}
	}
	if err := SetContextModelOptions(ctx, params); err != nil {
		t.Fatal(err)
	}
	if got, err := VideoFrameCount(ctx, nil, 6); err != nil || got != 9 {
		t.Fatalf("context model frame count: got %d, %v, want 9", got, err)
	}
	if _, err := VideoFrameCount(ctx, nil, 0); err == nil {
		t.Fatal("zero frame request accepted")
	}
}

func TestSaveAVIErrors(t *testing.T) {
	tmp := t.TempDir()
	good := []SDImage{makeGradient(8, 8, 0)}

	cases := []struct {
		name    string
		frames  []SDImage
		fps     int
		quality int
		wantErr bool
	}{
		{"no frames", nil, 8, 90, true},
		{"zero fps", good, 0, 90, true},
		{"quality 0", good, 8, 0, true},
		{"quality 101", good, 8, 101, true},
		{"mismatched size", []SDImage{makeGradient(8, 8, 0), makeGradient(16, 8, 0)}, 8, 90, true},
		{"ok", good, 8, 90, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(tmp, c.name+".avi")
			err := SaveAVI(path, c.frames, c.fps, c.quality)
			if (err != nil) != c.wantErr {
				t.Errorf("SaveAVI: got err=%v, wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestLoadPNGRoundTrip(t *testing.T) {
	src := makeGradient(32, 32, 50)

	pngPath := filepath.Join(t.TempDir(), "in.png")
	if err := src.SavePNG(pngPath); err != nil {
		t.Fatalf("SavePNG: %v", err)
	}

	got, err := LoadPNG(pngPath)
	if err != nil {
		t.Fatalf("LoadPNG: %v", err)
	}

	if got.Width != src.Width || got.Height != src.Height || got.Channel != src.Channel {
		t.Fatalf("dims: got %dx%dx%d, want %dx%dx%d",
			got.Width, got.Height, got.Channel,
			src.Width, src.Height, src.Channel)
	}
	if !bytes.Equal(got.Data, src.Data) {
		t.Errorf("Data: pixel mismatch after PNG round-trip")
	}
}
