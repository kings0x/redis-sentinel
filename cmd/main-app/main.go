package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {

	rdb := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:    "mymaster",
		SentinelAddrs: []string{"sentinel-1:26379", "sentinel-2:26379", "sentinel-3:26379"},
	})

	ctx := context.Background()

	for i := 0; ; i++ {
		err := rdb.Set(ctx, "countier", i, 0).Err()

		if err != nil {
			fmt.Printf("[%d] ERROR: %v\n", i, err)
		} else {
			fmt.Printf("[%d] OK\n", i)
		}

		time.Sleep(200 * time.Millisecond)

	}

}
