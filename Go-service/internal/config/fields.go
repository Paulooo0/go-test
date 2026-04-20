package config

type Config struct {
	Server  ServerConfig
	Backend BackendConfig
}

type ServerConfig struct {
	Port         string
	HTTPTimeout  int
	MaxIdleConns int
	MaxOpenConns int
}

type BackendConfig struct {
	APIURL   string
	Username string
	Password string
}
