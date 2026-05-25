package config

type Config struct {
	BoxID      string   `yaml:"box_id"`
	SerialDev  string   `yaml:"serial_dev"`
	Baud       int      `yaml:"baud"`
	RedisAddr  string   `yaml:"redis_addr"`
	RedisPass  string   `yaml:"redis_pass"`
	RedisDB    int      `yaml:"redis_db"`
	HTTPAddr   string   `yaml:"http_addr"`
	GridSize   [3]int   `yaml:"grid_size"`
	LogLevel   string   `yaml:"log_level"`
}

func Default() *Config {
	return &Config{
		BoxID:     "drying-room-01",
		SerialDev: "/dev/ttyUSB0",
		Baud:      115200,
		RedisAddr: "127.0.0.1:6379",
		RedisDB:   0,
		HTTPAddr:  ":8080",
		GridSize:  [3]int{4, 3, 3},
		LogLevel:  "info",
	}
}
