package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type RedisDB struct {
	mp      map[string]string
	expires map[string]int64
}

func NewRedisDB(file *os.File) *RedisDB {
	return &RedisDB{mp: map[string]string{}, expires: map[string]int64{}}
}

func (r *RedisDB) Set(key string, value string, ttl int64) {
	r.mp[key] = value
	if ttl != 0 {
		r.expires[key] = time.Now().Unix() + ttl

	}
	fmt.Println("Key ", key, "exp time: ", r.expires[key])
}

func (r *RedisDB) Get(key string) string {
	val, ok := r.mp[key]
	if !ok {
		return ""
	}
	if r.isKeyExpired(key) {
		r.Del(key)
		return ""
	}
	return val
}

// const TTL = 5 // TODO: change define place

func (r *RedisDB) Del(key string) error {
	_, ok := r.mp[key]
	if !ok {
		return errors.New("such key doesn't exist")
	}
	delete(r.mp, key)
	delete(r.expires, key)
	return nil
}

func (r *RedisDB) Pong() string {
	return "PONG"
}

func (r *RedisDB) Echo(commands []string) string {
	fmt.Println(commands)
	fmt.Println(strings.Join(commands, " "))
	return strings.Join(commands, " ")
}

func (r *RedisDB) Exists(key string) string { // TODO: should return int
	_, ok := r.mp[key]
	if ok {
		return "1"
	}
	return "0"
}

func (r *RedisDB) Keys(pattern string) string { // TODO: for now pattern is not used
	i := 1
	str := ""
	for key, _ := range r.mp {
		str += strconv.Itoa(i) + ")\n" + key
		i++
		if i != len(r.mp) {
			str += "\n"
		}
	}
	return str
}

func (r *RedisDB) Dbsize() string { //TODO: should return int
	return strconv.Itoa(len(r.mp))
}

func (r *RedisDB) isKeyExpired(key string) bool {
	_, ok := r.expires[key]
	if !ok {
		return false
	}
	if time.Now().Unix() > r.expires[key] {
		return true
	}
	return false
}
