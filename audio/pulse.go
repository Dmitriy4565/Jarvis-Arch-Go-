package audio

import (
	"fmt"
	"os/exec"
)

// CheckPulseAudio проверяет доступность PulseAudio
func CheckPulseAudio() error {
	cmd := exec.Command("pactl", "info")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("PulseAudio не запущен. Запустите: pulseaudio --start")
	}
	return nil
}

// GetDefaultSource возвращает имя default source
func GetDefaultSource() (string, error) {
	cmd := exec.Command("pactl", "get-default-source")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// RecordAudio записывает аудио через arecord
func RecordAudio(duration int, filename string) error {
	cmd := exec.Command("arecord",
		"--format", "S16_LE",
		"--rate", "16000",
		"--channels", "1",
		"--duration", fmt.Sprintf("%d", duration),
		"--file-type", "wav",
		filename)

	return cmd.Run()
}
