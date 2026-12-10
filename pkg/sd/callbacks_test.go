package sd

import (
	"testing"
	"unsafe"
)

func TestPreviewTrampolineCopiesFrames(t *testing.T) {
	testSetup(t)
	pixels := []byte{1, 2, 3, 4, 5, 6}
	tensor, err := imageTensor(SDImage{Width: 2, Height: 1, Channel: 3, Data: pixels})
	if err != nil {
		t.Fatal(err)
	}
	defer freeTensor(tensor)
	rawFrames := []uintptr{tensor}
	payload := cSamplingProgress{SamplePass: 2, StepSeconds: .25, Noisy: cProgressFrames{Count: 1, Frames: &rawFrames[0]}}
	stage := append([]byte("sampling"), 0)
	event := cGenerationProgress{Stage: &stage[0], Completed: 4, Total: 7, StageData: unsafe.Pointer(&payload)}
	raw := &event
	var data uintptr
	arguments := [2]unsafe.Pointer{unsafe.Pointer(&raw), unsafe.Pointer(&data)}

	var got []SDImage
	callbacksMu.Lock()
	previous := previewUserHandler
	previewUserHandler = func(gotStep int, callbackFrames []SDImage, gotNoisy bool) {
		if gotStep != 4 {
			t.Errorf("step: got %d, want 4", gotStep)
		}
		if !gotNoisy {
			t.Error("noisy: got false, want true")
		}
		got = callbackFrames
	}
	callbacksMu.Unlock()
	t.Cleanup(func() {
		callbacksMu.Lock()
		previewUserHandler = previous
		callbacksMu.Unlock()
	})

	generationProgressTrampoline(nil, nil, &arguments[0], nil)
	pixels[0] = 99

	if len(got) != 1 {
		t.Fatalf("frames length: got %d, want 1", len(got))
	}
	if got[0].Data[0] != 1 {
		t.Errorf("copied pixel: got %d, want 1", got[0].Data[0])
	}
}

func TestBackendEvalTrampolineStoresBoolResult(t *testing.T) {
	var tensorStorage byte
	tensorPointer := unsafe.Pointer(&tensorStorage)
	wantTensor := Tensor(uintptr(tensorPointer))
	ask := uint8(1)
	var data unsafe.Pointer
	arguments := [3]unsafe.Pointer{unsafe.Pointer(&tensorPointer), unsafe.Pointer(&ask), unsafe.Pointer(&data)}

	callbacksMu.Lock()
	previous := backendEvalUserHandler
	backendEvalUserHandler = func(tensor Tensor, gotAsk bool) bool {
		if tensor != wantTensor {
			t.Errorf("tensor: got %#x, want %#x", tensor, wantTensor)
		}
		if !gotAsk {
			t.Error("ask: got false, want true")
		}
		return true
	}
	callbacksMu.Unlock()
	t.Cleanup(func() {
		callbacksMu.Lock()
		backendEvalUserHandler = previous
		callbacksMu.Unlock()
	})

	var result uint8
	backendEvalTrampoline(nil, unsafe.Pointer(&result), &arguments[0], nil)
	if result != 1 {
		t.Errorf("result: got %d, want 1", result)
	}
}
