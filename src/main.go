package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/emerikaji/neoned2/naolib"
	"github.com/redis/go-redis/v9"
)

func main() {
	cache := &naolib.Cache{DB: redis.NewClient(&redis.Options{
		Addr:         os.Getenv("REDIS_ADDR"),
		Password:     os.Getenv("REDIS_PASS"),
		DB:           0,
		DialTimeout:  500 * time.Millisecond,
		ReadTimeout:  500 * time.Millisecond,
		WriteTimeout: 500 * time.Millisecond,
	})}

	siri, err := cache.StopMonitoring(context.Background(), "FR_NAOLIB:Quay:95")
	fmt.Println(siri.Siri.ServiceDelivery.StopMonitoringDelivery, err)
}
