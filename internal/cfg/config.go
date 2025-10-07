package cfg

import (
	"github.com/wb-go/wbf/config"
	"log"
)

type Config struct {
	DockerComposeMode bool
	Port              string
	RabbitMQURL       string
	MailServer        string
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
}

func GetConfig() *Config {
	conf := config.New()
	err := conf.Load(".env", "", "")
	if err != nil {
		log.Fatalf("Ошибка загрузки файла .env: %v", err)
	}
	dockerComposeMode := conf.GetString("DOCKER_COMPOSE_MODE")

	return &Config{
		DockerComposeMode: dockerComposeMode == "true",
		Port:              conf.GetString("PORT"),
		RabbitMQURL:       conf.GetString("RABBITMQ_URL"),
		MailServer:        conf.GetString("MAIL_SERVER_URL"),
		RedisAddr:         conf.GetString("REDIS_ADDR"),
		RedisPassword:     conf.GetString("REDIS_PASSWORD"),
		RedisDB:           0,
	}
}
