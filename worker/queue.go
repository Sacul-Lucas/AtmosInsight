package main

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

func declareQueues(ch *amqp.Channel) error {
	const (
		mainQueue  = "weather.logs"
		retryQueue = "weather.logs.retry"
		dlqQueue   = "weather.logs.dlq"
	)

	// 1. Fila principal:
	// Mensagens rejeitadas serão encaminhadas para a fila de retry.
	mainArgs := amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": retryQueue,
	}

	_, err := ch.QueueDeclare(
		mainQueue,
		true,
		false,
		false,
		false,
		mainArgs,
	)
	if err != nil {
		return fmt.Errorf("failed to declare %s: %w", mainQueue, err)
	}

	// 2. Fila de mensagens que excederam o limite de tentativas.
	_, err = ch.QueueDeclare(
		dlqQueue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare %s: %w", dlqQueue, err)
	}

	// 3. Fila de retry:
	// Após 10 segundos, as mensagens retornam à fila principal.
	retryArgs := amqp.Table{
		"x-message-ttl":             int32(10000),
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": mainQueue,
	}

	_, err = ch.QueueDeclare(
		retryQueue,
		true,
		false,
		false,
		false,
		retryArgs,
	)
	if err != nil {
		return fmt.Errorf("failed to declare %s: %w", retryQueue, err)
	}

	return nil
}
