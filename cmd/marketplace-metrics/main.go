package main

import (
	"fmt"
	"log"
	"time"

	"marketplace-metrics-go/infrai"
)

func main() {
	client, err := infrai.NewFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}

	metric := infrai.Metric{
		Type:  "counter",
		Name:  "marketplace.orders.completed",
		Value: 1,
		Tags:  map[string]string{"source": "checkout", "region": "ap-southeast-1"},
	}
	requestID := fmt.Sprintf("marketplace-order-%d", time.Now().UnixNano())
	if err := client.Report(metric, requestID); err != nil {
		log.Fatal(err)
	}
	fmt.Println("reported marketplace.orders.completed")
}
