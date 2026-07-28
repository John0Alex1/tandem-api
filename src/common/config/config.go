package common

import (
	"fmt"
	"os"

	jwtauth "tandem-api/src/common/auth"

	"github.com/joho/godotenv"
)

type ConfigDB struct {
	Host,
	Password,
	Username,
	SSLMode,
	Dbname,
	Port string
}

type ConfigApp struct {
	Port string
}

type Config struct {
	App *ConfigApp
	DB  *ConfigDB
}

func NewConfig() *Config {
	// .env es solo para desarrollo local; en contenedor las variables vienen
	// del entorno, asi que su ausencia no debe ser fatal.
	if err := godotenv.Load(".env"); err != nil {
		fmt.Println("No .env file found, using environment variables")
	}

	jwtauth.InitJWT()

	return &Config{
		App: &ConfigApp{Port: os.Getenv("HTTP_PORT")},
		DB: &ConfigDB{
			Host:     os.Getenv("DB_HOST"),
			Password: os.Getenv("DB_PASSWORD"),
			Username: os.Getenv("DB_USER_NAME"),
			SSLMode:  os.Getenv("DB_SSLMODE"),
			Dbname:   os.Getenv("DB_NAME"),
			Port:     os.Getenv("DB_PORT"),
		},
	}
}
