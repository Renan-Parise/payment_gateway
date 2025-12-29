package configuration

type Config struct {
	App      App
	Server   Server
	Database Database
	Redis    Redis
	JWT      JWT
}

type JWT struct {
	Secret   string
	Issuer   string
	Duration int
}

type App struct {
	Name        string
	Environment string
	Debug       bool
}

type Server struct {
	Host         string
	Port         string
	ReadTimeout  int
	WriteTimeout int
}

type Database struct {
	URI      string
	PoolSize int
}

type Redis struct {
	Address          string
	Username         string
	Password         string
	Database         int
	DefaultMaxLength int64
}

func (s Server) Address() string {
	if s.Host == "" {
		return ":" + s.Port
	}
	return s.Host + ":" + s.Port
}

func (c Config) Health() string {
	return "http://localhost:" + c.Server.Port + "/health"
}
