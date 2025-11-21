package main

import (
    "context"
    "fmt"
    "log"

    "github.com/segmentio/kafka-go"
)

func main() {
    topic := "my-topic"
    broker := "localhost:9092"
    groupID := "group-1"

    reader := kafka.NewReader(kafka.ReaderConfig{
        Brokers: []string{broker},
        Topic:   topic,
        GroupID: groupID,
    })
    defer reader.Close()

    fmt.Println("Starting consumer...")

    for {
        msg, err := reader.ReadMessage(context.Background())
        if err != nil {
            log.Fatal(err)
        }

        fmt.Printf("received: key=%s value=%s partition=%d offset=%d\n",
            string(msg.Key),
            string(msg.Value),
            msg.Partition,
            msg.Offset,
        )
    }
}
