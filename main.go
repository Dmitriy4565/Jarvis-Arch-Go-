package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	fmt.Println("🚀 Джарвис запускается...")

	// Проверяем зависимости
	recorder, err := findAudioRecorder()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✅ Используем аудио-рекордер: %s\n", recorder)
	fmt.Println("🎤 Джарвис слушает... Скажите 'Джарвис' для активации")

	for {
		// Слушаем и распознаем речь
		text, err := listenAndRecognize(recorder)
		if err != nil {
			log.Printf("Ошибка распознавания: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}

		if text != "" {
			fmt.Printf("📝 Распознано: %s\n", text)
			processCommand(text)
		}

		time.Sleep(1 * time.Second)
	}
}

// findAudioRecorder ищет доступный способ записи аудио
func findAudioRecorder() (string, error) {
	// Проверяем arecord (ALSA)
	if _, err := exec.LookPath("arecord"); err == nil {
		return "arecord", nil
	}

	// Проверяем parecord (PulseAudio)
	if _, err := exec.LookPath("parecord"); err == nil {
		return "parecord", nil
	}

	// Проверяем ffmpeg
	if _, err := exec.LookPath("ffmpeg"); err == nil {
		return "ffmpeg", nil
	}

	return "", fmt.Errorf("не найден ни один аудио-рекордер. Установите: sudo pacman -S alsa-utils")
}

func listenAndRecognize(recorder string) (string, error) {
	// Создаем временный файл для записи
	tmpfile, err := os.CreateTemp("", "jarvis_*.wav")
	if err != nil {
		return "", err
	}
	tmpfile.Close()
	defer os.Remove(tmpfile.Name())

	// Записываем аудио в зависимости от доступного рекордера
	var cmd *exec.Cmd

	switch recorder {
	case "arecord":
		cmd = exec.Command("arecord",
			"--format", "S16_LE",
			"--rate", "16000",
			"--channels", "1",
			"--duration", "3",
			"--file-type", "wav",
			tmpfile.Name())
	case "parecord":
		cmd = exec.Command("parecord",
			"--rate=16000",
			"--channels=1",
			"--format=s16le",
			"--duration=3",
			tmpfile.Name())
	case "ffmpeg":
		cmd = exec.Command("ffmpeg",
			"-f", "pulse",
			"-i", "default",
			"-ar", "16000",
			"-ac", "1",
			"-t", "3",
			"-f", "wav",
			tmpfile.Name(),
			"-y")
	default:
		return "", fmt.Errorf("неподдерживаемый рекордер: %s", recorder)
	}

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("ошибка записи аудио: %v", err)
	}

	// Распознаем речь через Vosk
	return recognizeWithVosk(tmpfile.Name())
}

func recognizeWithVosk(audioFile string) (string, error) {
	modelPath := os.Getenv("HOME") + "/.local/share/vosk/vosk-model-small-ru-0.22"

	// Проверяем существование модели
	if _, err := os.Stat(modelPath); os.IsNotExist(err) {
		return "", fmt.Errorf("модель Vosk не найдена по пути: %s", modelPath)
	}

	pythonScript := fmt.Sprintf(`
import sys
import json
from vosk import Model, KaldiRecognizer
import wave

try:
    model = Model("%s")
    wf = wave.open("%s", "rb")
    
    if wf.getnchannels() != 1:
        print("ERROR: Audio must be mono")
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
		return "", fmt.Errorf("ошибка распознавания: %v", err)
	}

	return strings.TrimSpace(string(output)), nil
}

func processCommand(text string) {
	lowerText := strings.ToLower(text)

	if strings.Contains(lowerText, "джарвис") {
		fmt.Println("✅ Джарвис активирован!")

		if strings.Contains(lowerText, "дома") {
			handleHomeCommand()
		} else if strings.Contains(lowerText, "музык") || strings.Contains(lowerText, "включи") {
			handleMusicCommand()
		} else if strings.Contains(lowerText, "привет") || strings.Contains(lowerText, "здравствуй") {
			speak("Здравствуйте, сэр")
		} else {
			speak("Чем могу помочь, сэр?")
		}
	}
}

func handleHomeCommand() {
	speak("С возвращением, сэр")
	time.Sleep(1 * time.Second)
	playACDC()
}

func handleMusicCommand() {
	speak("Включаю AC/DC")
	playACDC()
}

func speak(text string) {
	fmt.Printf("🗣️  Джарвис: %s\n", text)
	cmd := exec.Command("espeak", "-v", "ru", "-s", "150", text)
	if err := cmd.Run(); err != nil {
		log.Printf("Ошибка синтеза речи: %v", err)
	}
}

func playACDC() {
	fmt.Println("🎵 Включаю AC/DC в Яндекс.Музыке...")
	cmd := exec.Command("xdg-open", "https://music.yandex.ru/artist/31237")
	if err := cmd.Start(); err != nil {
		log.Printf("Ошибка открытия браузера: %v", err)
	}
}

// Функция для проверки всех зависимостей
func checkDependencies() error {
	// Проверяем обязательные зависимости
	dependencies := []string{
		"espeak",   // Синтез речи
		"python3",  // Для Vosk
		"xdg-open", // Для открытия браузера
	}

	for _, dep := range dependencies {
		if _, err := exec.LookPath(dep); err != nil {
			return fmt.Errorf("не найдена зависимость: %s", dep)
		}
	}

	// Проверяем PulseAudio
	if err := exec.Command("pactl", "info").Run(); err != nil {
		return fmt.Errorf("PulseAudio не запущен. Запустите: pulseaudio --start")
	}

	return nil
}
