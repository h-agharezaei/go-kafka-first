package main

import (
    "context"
    "fmt"
    "log"
    "math/rand"
    "time"

    "github.com/segmentio/kafka-go"
)

func main() {
    topic := "my-topic"
    broker := "localhost:9092"

    // Writer با امکان انتخاب Partition
    writer := kafka.NewWriter(kafka.WriterConfig{
        Brokers:  []string{broker},
        Topic:    topic,
        Balancer: &kafka.Hash{}, // پیام‌ها با Key به Partition مشخص می‌روند
    })
    defer writer.Close()

    rand.Seed(time.Now().UnixNano())

    for i := 1; i <= 10; i++ {
        key := fmt.Sprintf("key-%d", rand.Intn(3)) // کلید تصادفی بین 0 تا 2
        value := fmt.Sprintf("message-%d", i)

        err := writer.WriteMessages(context.Background(),
            kafka.Message{
                Key:   []byte(key),
                Value: []byte(value),
            },
        )
        if err != nil {
            log.Fatal("failed to write message:", err)
        }

        fmt.Printf("sent: key=%s value=%s\n", key, value)
    }
}
