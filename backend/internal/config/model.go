package config

type Config struct {
	App        App
	Server     Server
	Database   Database
	JWT        JWT
	CORS       CORS
	Security   Security
	Pagination Pagination
}

type App struct {
	Env         string
	FrontendURL string
}

type Server struct {
	Host                  string
	Port                  string
	ReadTimeoutSeconds    int
	WriteTimeoutSeconds   int
	IdleTimeoutSeconds    int
	RequestTimeoutSeconds int
	BodyLimitBytes        int
	TrustedProxies        []string
}

type Database struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	Tz              string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime int
	PingTimeout     int
}

type JWT struct {
	Secret          string
	ExpirationHours int
}

type CORS struct {
	AllowOrigins string
	AllowMethods string
	AllowHeaders string
}

type Security struct {
	EnableSecurityHeaders bool
}

type Pagination struct {
	DefaultLimit int
	MaxLimit     int
}
