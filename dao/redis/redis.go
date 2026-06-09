package redis

import (
	"bluebell/settings"
	"fmt"

	"github.com/go-redis/redis"
)

var rdb *redis.Client
var Nil =redis.Nil

func Init(cfg *settings.RedisConfig) error {
	rdb = redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%v:%v",cfg.Host,cfg.Port),
		Password:cfg.Password,
		DB:cfg.DB,
		PoolSize: cfg.PoolSize,
		//MinIdleConns: cfg.MinIdleConns,
	})

	_,err:=rdb.Ping().Result()
	if err!=nil{
		return err
	}
	return nil
}

func Close(){
	_=rdb.Close()
}
