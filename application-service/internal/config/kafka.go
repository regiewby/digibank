package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/IBM/sarama"
	"github.com/regiewby/digibank/application-service/internal/server/config"
)

func NewKafkaConsumerGroup(appConfig *config.AppConfig, log *slog.Logger) sarama.ConsumerGroup {
	if log == nil {
		log = slog.Default()
	}

	saramaConfig := sarama.NewConfig()
	saramaConfig.Consumer.Return.Errors = true

	if appConfig.Kafka.AutoOffsetReset == "earliest" {
		saramaConfig.Consumer.Offsets.Initial = sarama.OffsetOldest
	} else {
		saramaConfig.Consumer.Offsets.Initial = sarama.OffsetNewest
	}

	brokers := parseBrokers(appConfig.Kafka.BootstrapServers)
	if len(brokers) == 0 {
		log.Error("kafka bootstrap servers not configured")
		os.Exit(1)
	}

	groupID := appConfig.Kafka.GroupID

	consumerGroup, err := sarama.NewConsumerGroup(brokers, groupID, saramaConfig)
	if err != nil {
		log.Error("failed to create kafka consumer group", "error", err)
		os.Exit(1)
	}

	log.Info("Kafka consumer group initialized", "brokers", brokers, "group_id", groupID)
	return consumerGroup
}

func NewKafkaProducer(appConfig *config.AppConfig, log *slog.Logger) sarama.SyncProducer {
	if log == nil {
		log = slog.Default()
	}

	if !appConfig.Kafka.ProducerEnabled {
		log.Info("Kafka producer is disabled")
		return nil
	}

	saramaConfig := sarama.NewConfig()
	saramaConfig.Producer.Return.Successes = true
	saramaConfig.Producer.RequiredAcks = sarama.WaitForAll
	saramaConfig.Producer.Retry.Max = 3

	brokers := parseBrokers(appConfig.Kafka.BootstrapServers)
	if len(brokers) == 0 {
		log.Error("kafka bootstrap servers not configured")
		os.Exit(1)
	}

	producer, err := sarama.NewSyncProducer(brokers, saramaConfig)
	if err != nil {
		log.Error("failed to create kafka producer", "error", err)
		os.Exit(1)
	}

	log.Info("Kafka producer initialized", "brokers", brokers)
	return producer
}

func parseBrokers(raw string) []string {
	var brokers []string
	for _, b := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(b); trimmed != "" {
			brokers = append(brokers, trimmed)
		}
	}
	return brokers
}
