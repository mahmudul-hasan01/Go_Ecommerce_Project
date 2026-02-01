package config

type Config struct {
	Version     string
	ServiceName string
	HttpPort    int
}

func LoadConfig() *Config {
	return &Config{
		Version:     "1.0.0",
		ServiceName: "go-backend",
		HttpPort:    8080,
	}
}
