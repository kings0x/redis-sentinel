package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var acquireScript = redis.NewScript(`
if redis.call("SET", KEYS[1], ARGV[1], "NX", "PX", ARGV[2]) then
  return redis.call("INCR", KEYS[2])
else
  return nil
end
`)

var writeScript = redis.NewScript(`
local last = tonumber(redis.call("GET", KEYS[1]) or "0")
if tonumber(ARGV[1]) >= last then
  redis.call("SET", KEYS[1], ARGV[1])
  redis.call("SET", KEYS[2], ARGV[2])
  return "ACCEPTED"
else
  return "REJECTED token " .. ARGV[1] .. " <= last_seen " .. last
end
`)

func main() {
	ctx := context.Background()
	rdb := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:    "mymaster",
		SentinelAddrs: []string{"sentinel-1:26379", "sentinel-2:26379", "sentinel-3:26379"},
	})

	fmt.Println("[A] trying to acquire lock...")
	res, err := acquireScript.Run(ctx, rdb, []string{"resource:lock", "resource:fencing_token"}, "process-A", 5000).Result()
	if err != nil {
		fmt.Println("[A] failed to acquire lock:", err)
		return
	}
	token := res.(int64)
	fmt.Printf("[A] acquired lock, fencing token = %d\n", token)

	fmt.Println("[A] simulating a 7s pause (GC stall / VM freeze)...")
	time.Sleep(7 * time.Second)

	fmt.Println("[A] waking up, still believes it holds the lock. Attempting write...")
	out, err := writeScript.Run(ctx, rdb,
		[]string{"resource:last_token", "resource:value"},
		token, "written-by-A",
	).Result()
	if err != nil {
		fmt.Println("[A] write error:", err)
		return
	}
	fmt.Println("[A] write result:", out)
}
