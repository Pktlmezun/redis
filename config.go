package main

import "os"

type RedisConfig struct {
	mp      map[string]string
	expires map[string]int64
}

func NewConfig(file *os.File) *RedisConfig {
	_, mp := dumpAOF(file)
	return &RedisConfig{mp: mp, expires: map[string]int64{}}
}
