package config

import (
	"errors"
	"io/fs"
	"net"
	"net/url"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	DatabaseURL string
	Addr        string
	CORSOrigin  string
}

func Load() (Config, error) {
	v := viper.New()
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	v.AutomaticEnv()
	v.SetDefault("APP_ADDR", "127.0.0.1:8080")
	v.SetDefault("CORS_ORIGIN", "http://localhost:5173")
	if err := v.ReadInConfig(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, err
	}
	c := Config{v.GetString("DATABASE_URL"), v.GetString("APP_ADDR"), v.GetString("CORS_ORIGIN")}

	u, err := url.Parse(c.DatabaseURL)
	if err != nil || u.Host == "" {
		return c, errors.New("DATABASE_URL harus berupa URL postgresql://")
	}
	local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"
	mode := u.Query().Get("sslmode")
	if !local && mode != "require" && !strings.HasPrefix(mode, "verify-") {
		return c, errors.New("DATABASE_URL wajib memakai sslmode=require atau verify-full")
	}
	host, _, err := net.SplitHostPort(c.Addr)
	if err != nil || (host != "127.0.0.1" && host != "localhost") {
		return c, errors.New("APP_ADDR hanya boleh localhost")
	}
	return c, nil
}
