package main

import (
	"errors"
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
