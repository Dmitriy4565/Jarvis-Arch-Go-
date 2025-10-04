package config

type Config struct {
	WakeWord   string `yaml:"wake_word"`
	ModelPath  string `yaml:"model_path"`
	SampleRate int    `yaml:"sample_rate"`
	Channels   int    `yaml:"channels"`
	Music      struct {
		DefaultArtist string `yaml:"default_artist"`
		DefaultTrack  string `yaml:"default_track"`
	} `yaml:"music"`
}

func Load() *Config {
	return &Config{
		WakeWord:   "джарвис",
		ModelPath:  "~/.local/share/vosk/vosk-model-small-ru-0.22",
		SampleRate: 16000,
		Channels:   1,
		Music: struct {
			DefaultArtist string `yaml:"default_artist"`
			DefaultTrack  string `yaml:"default_track"`
		}{
			DefaultArtist: "AC/DC",
			DefaultTrack:  "Back In Black",
		},
	}
}
