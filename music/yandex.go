package music

import (
	"fmt"
	"os/exec"
)

// PlayACDC включает AC/DC в Яндекс.Музыке
func PlayACDC() error {
	fmt.Println("🎵 Включаю AC/DC...")

	// Открываем Яндекс.Музыку в браузере
	cmd := exec.Command("xdg-open", "https://music.yandex.ru/artist/31237")
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ошибка открытия браузера: %v", err)
	}

	return nil
}

// PlayTrack пытается включить конкретный трек
func PlayTrack(artist, track string) error {
	url := fmt.Sprintf("https://music.yandex.ru/search?text=%s %s", artist, track)
	cmd := exec.Command("xdg-open", url)
	return cmd.Start()
}
