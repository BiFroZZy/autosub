package configs

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Configs struct {
	API_KEY	string `envconfig:"API_KEY"`
	MODEL string `envconfig:"MODEL"`
}

func Load() (*Configs, error) {
	var cfg Configs 
	if err := godotenv.Load(); err != nil{
		panic(err)
	}
	if err := envconfig.Process("", &cfg); err != nil{
		panic(err)
	}
	return &cfg, nil
}