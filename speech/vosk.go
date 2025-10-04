package speech

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type VoskResult struct {
	Text string `json:"text"`
}

// Recognize распознает речь из аудиофайла
func Recognize(audioFile string, modelPath string) (string, error) {
	// Проверяем существование модели
	if _, err := exec.LookPath("vosk-transcriber"); err == nil {
		return recognizeWithTranscriber(audioFile, modelPath)
	}
	return recognizeWithPython(audioFile, modelPath)
}

func recognizeWithTranscriber(audioFile, modelPath string) (string, error) {
	cmd := exec.Command("vosk-transcriber",
		"-m", modelPath,
		"-i", audioFile)

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("vosk-transcriber error: %v", err)
	}

	var result VoskResult
	if err := json.Unmarshal(output, &result); err != nil {
		return "", err
	}

	return strings.TrimSpace(result.Text), nil
}

func recognizeWithPython(audioFile, modelPath string) (string, error) {
	pythonScript := fmt.Sprintf(`
import sys
import json
from vosk import Model, KaldiRecognizer
import wave

try:
    model = Model("%s")
    wf = wave.open("%s", "rb")
    
    if wf.getnchannels() != 1 or wf.getsampwidth() != 2 or wf.getcomptype() != "NONE":
        print("ERROR: Audio file must be WAV format mono PCM")
        sys.exit(1)
        
    rec = KaldiRecognizer(model, wf.getframerate())
    rec.SetWords(True)

    results = []
    while True:
        data = wf.readframes(4000)
        if len(data) == 0:
            break
        if rec.AcceptWaveform(data):
            result = json.loads(rec.Result())
            results.append(result)

    final_result = json.loads(rec.FinalResult())
    print(final_result.get("text", ""))
    
except Exception as e:
    print(f"ERROR: {e}")
    sys.exit(1)
`, modelPath, audioFile)

	cmd := exec.Command("python3", "-c", pythonScript)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("python recognition error: %v", err)
	}

	return strings.TrimSpace(string(output)), nil
}
