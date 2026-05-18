package config

type Config struct {
	AppEnv   string
	AppPort  string
	DB       DBConfig
	LogLevel string
}

type DBConfig struct {
	Host, Port, User, Password, Name string
	MaxConns, MinConns               int32
}
