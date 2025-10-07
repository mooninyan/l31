package main

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/wb-go/wbf/zlog"
	"log"
	"notification-service/internal/adapters/listener"
	"notification-service/internal/adapters/rabbitmq"
	"notification-service/internal/adapters/redis"
	"notification-service/internal/cfg"
	"notification-service/internal/transport/http"
	"notification-service/internal/transport/smtp"
	"notification-service/internal/usecase/notification"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var composeFiles = []string{
	"docker/rabbitmq.yml",
	"docker/redis.yml",
	"docker/mailhog.yml",
}

func main() {
	zlog.InitConsole()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigs
		zlog.Logger.Info().Msg(fmt.Sprintf("sig recieved: %s\n", sig))
		cancel()
	}()

	conf := cfg.GetConfig()
	if conf.DockerComposeMode {
		var startedContainers []string
		startedContainers, failed := startContainers(startedContainers)
		if failed {
			return
		}
		err := waitForContainers(60 * time.Second)
		if err != nil {
			zlog.Logger.Error().Msg(err.Error())
			return
		}
		defer cleanup(startedContainers)
	}

	router := gin.Default()

	mq, err := rabbitmq.NewRabbitMQ(conf)
	if err != nil {
		zlog.Logger.Error().Msg(fmt.Sprintf("rabbitMq failed: %s", err))
		return
	}
	defer mq.Close()
	redisStorage := redis.NewRedisStorage(conf)
	defer redisStorage.Close()
	client := smtp.NewClient(conf.MailServer)
	service := notification.NewNotificationService(redisStorage, mq, client)
	notiHandler := http.NewNotificationHandler(service)
	lr := listener.NewNotificationListener(mq, service)
	go func() {
		err1 := lr.Listen(ctx)
		if err1 != nil {
			zlog.Logger.Error().Msg(err1.Error())
		}
	}()
	router.StaticFile("/", "./front/index.html") // Укажите путь к вашему HTML файлу
	router.POST("/notify", notiHandler.CreateNotification)
	router.GET("/notify/:id", notiHandler.GetNotification)
	router.DELETE("/notify/:id", notiHandler.DeleteNotification)

	go func() {
		zlog.Logger.Info().Msg("starting server")
		if err1 := router.Run(":8080"); err1 != nil {
			log.Fatalf("Failed to run server: %v", err1)
		}
		zlog.Logger.Info().Msg("server goroutine ended")
		cancel()
	}()

	<-ctx.Done()
	zlog.Logger.Info().Msg("Shutdown initialized")
}
