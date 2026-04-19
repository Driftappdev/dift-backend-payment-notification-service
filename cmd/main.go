package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dift_backend_go/notification-service/config"
	"dift_backend_go/notification-service/internal/integration/event"
	mqtt "dift_backend_go/notification-service/internal/integration/mqtt_client"
	"dift_backend_go/notification-service/internal/service"
	"dift_backend_go/notification-service/internal/servicecore"
)

func main() {
	cfg := config.LoadConfig()
	health := servicecore.HealthController("notification-service", "v1")
	log.Printf("service=%s version=%s status=%s", health.Service, health.Version, health.Status)

	kafkaConsumer := event.NewKafkaConsumer(cfg.KafkaBrokers, cfg.KafkaGroup)
	orderPublisher := event.NewKafkaPublisher(cfg.KafkaBrokers)
	driverPublisher := event.NewKafkaPublisher(cfg.KafkaBrokers)
	mqttClient := mqtt.NewMQTTClient(cfg.MQTTBroker, "notification-service", 1, cfg.MQTTSecure)

	svc := service.NewNotificationService(cfg, kafkaConsumer, mqttClient, orderPublisher, driverPublisher)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go svc.StartListening(ctx)

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	<-sigs
	cancel()

	done := make(chan struct{})
	go func() {
		_ = orderPublisher.Close()
		_ = driverPublisher.Close()
		_ = kafkaConsumer.Close()
		mqttClient.Close()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		log.Println("timeout waiting for shutdown")
	}
}
