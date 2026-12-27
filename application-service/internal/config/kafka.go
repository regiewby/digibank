package config

import (
	"os"
	"strings"

	"github.com/IBM/sarama"
	"github.com/regiewby/digibank/application-service/internal/server/config"
	"github.com/regiewby/digibank/common/slog"
)

const kafkaLogTag = "config.kafka"

func NewKafkaConsumerGroup(appConfig *config.AppConfig) sarama.ConsumerGroup {
	saramaConfig := sarama.NewConfig()
	saramaConfig.Consumer.Return.Errors = true

	if appConfig.Kafka.AutoOffsetReset == "earliest" {
		saramaConfig.Consumer.Offsets.Initial = sarama.OffsetOldest
	} else {
		saramaConfig.Consumer.Offsets.Initial = sarama.OffsetNewest
	}

	brokers := parseBrokers(appConfig.Kafka.BootstrapServers)
	if len(brokers) == 0 {
		slog.Default().Error(kafkaLogTag, "kafka bootstrap servers not configured")
		os.Exit(1)
	}

	groupID := appConfig.Kafka.GroupID

	consumerGroup, err := sarama.NewConsumerGroup(brokers, groupID, saramaConfig)
	if err != nil {
		slog.Default().Error(kafkaLogTag, "failed to create kafka consumer group", slog.Err(err))
		os.Exit(1)
	}

	slog.Default().Info(kafkaLogTag, "Kafka consumer group initialized", slog.Any("brokers", brokers), slog.String("group_id", groupID))
	return consumerGroup
}

func NewKafkaProducer(appConfig *config.AppConfig) sarama.SyncProducer {
	if !appConfig.Kafka.ProducerEnabled {
		slog.Default().Info(kafkaLogTag, "Kafka producer is disabled")
		return nil
	}

	saramaConfig := sarama.NewConfig()
	saramaConfig.Producer.Return.Successes = true
	saramaConfig.Producer.RequiredAcks = sarama.WaitForAll
	saramaConfig.Producer.Retry.Max = 3

	brokers := parseBrokers(appConfig.Kafka.BootstrapServers)
	if len(brokers) == 0 {
		slog.Default().Error(kafkaLogTag, "kafka bootstrap servers not configured")
		os.Exit(1)
	}

	producer, err := sarama.NewSyncProducer(brokers, saramaConfig)
	if err != nil {
		slog.Default().Error(kafkaLogTag, "failed to create kafka producer", slog.Err(err))
		os.Exit(1)
	}

	slog.Default().Info(kafkaLogTag, "Kafka producer initialized", slog.Any("brokers", brokers))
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
