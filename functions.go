package main

import (
	"errors"
	"fmt"
	"strings"
)

func Get(key string, mp map[string]string) string {
	val, ok := mp[key]
	if !ok {
		return ""
	}
	return val
}

func Set(key string, value string, mp map[string]string) {
	mp[key] = value
}

func Del(key string, mp map[string]string) error {
	_, ok := mp[key]
	if !ok {
		return errors.New("such key doesn't exist")
	}
	delete(mp, key)
	return nil
}

func Pong() string {
	return "PONG"
}

func Echo(commands []string) string {
	fmt.Println(commands)
	fmt.Println(strings.Join(commands, " "))
	return strings.Join(commands, " ")
}

func Exists(key string, mp map[string]string) string { // TODO: should return int
	_, ok := mp[key]
	if ok {
		return "1"
	}
	return "0"
}
