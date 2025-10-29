package utils

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var RedisClientDB3 *redis.Client

type RedisCredential struct {
	DB           int
	PASSWORD     string
	IP           string
	POOLSIZE     int
	READTIMEOUT  int
	WRITETIMEOUT int
	MAXRETRIES   int
}

func redisConnection(Input RedisCredential) (*redis.Client, error) {
	defer PanicHandler(true, false, "Panic encountered in redisConnection function.")
	var err error
	redisClient := redis.NewClient(&redis.Options{
		Addr:         Input.IP,
		Password:     Input.PASSWORD,
		DB:           Input.DB,
		PoolSize:     Input.POOLSIZE,
		ReadTimeout:  time.Duration(Input.READTIMEOUT) * time.Second,
		WriteTimeout: time.Duration(Input.WRITETIMEOUT) * time.Second,
		MaxRetries:   Input.MAXRETRIES,
	})

	statusCmd := redisClient.Ping(context.Background())
	if err := statusCmd.Err(); err != nil {
		return nil, err
	} else {
		fmt.Println("Redis connection established")
	}

	return redisClient, err
}
func checkRedisConnection(Client *redis.Client, db int, server string) (*redis.Client, error) {
	defer PanicHandler(true, false, "Panic encountered in checkRedisConnection function.")
	var err error
	if Client != nil {
		statusCmd := Client.Ping(context.Background())
		err = statusCmd.Err()
	} else {
		var Data RedisCredential
		Data.IP = GetString("redis." + server + ".ip")
		Data.PASSWORD = GetSecret("redis." + server + ".password")
		Data.POOLSIZE = GetInt("redis." + server + ".poolsize")
		Data.READTIMEOUT = GetInt("redis." + server + ".readtimeout")
		Data.WRITETIMEOUT = GetInt("redis." + server + ".writetimeout")
		Data.MAXRETRIES = GetInt("redis." + server + ".maxretries")
		Data.DB = db
		Client, err = redisConnection(Data)
	}
	return Client, err
}
func GetRedisConnection(db int, server string) (*redis.Client, error) {
	defer PanicHandler(true, false, "Panic encountered in GetRedisConnection function.")
	var err error
	switch db {
	case 3:
		RedisClientDB3, err = checkRedisConnection(RedisClientDB3, db, server)
		return RedisClientDB3, err
	}

	return nil, err
}
