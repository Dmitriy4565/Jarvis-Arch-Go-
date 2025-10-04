package tts

import (
	"fmt"
	"os/exec"
)

// Speak произносит текст через espeak
func Speak(text string) error {
	fmt.Printf("🗣️  Джарвис: %s\n", text)

	cmd := exec.Command("espeak", "-v", "ru", "-s", "150", text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ошибка синтеза речи: %v", err)
	}
	return nil
}

// SpeakAsync произносит текст асинхронно
func SpeakAsync(text string) {
	go func() {
		if err := Speak(text); err != nil {
			fmt.Printf("Ошибка TTS: %v\n", err)
		}
	}()
}
