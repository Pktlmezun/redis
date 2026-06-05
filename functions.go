package main

// import (
// 	"errors"
// 	"fmt"
// 	"strconv"
// 	"strings"
// 	"time"
// )

// const TTL = 5 // TODO: change define place

// func Get(key string, mp map[string]string, expires map[string]int64) string {
// 	val, ok := mp[key]
// 	if !ok {
// 		return ""
// 	}
// 	if isKeyExpired(key, expires) {
// 		Del(key, mp, expires)
// 		return ""
// 	}
// 	return val
// }

// func Set(key string, value string, mp map[string]string, expires map[string]int64) {
// 	mp[key] = value
// 	expires[key] = time.Now().Unix() + TTL
// 	fmt.Println("Key ", key, "exp time: ", expires[key])
// }

// func Del(key string, mp map[string]string, expires map[string]int64) error {
// 	_, ok := mp[key]
// 	if !ok {
// 		return errors.New("such key doesn't exist")
// 	}
// 	delete(mp, key)
// 	delete(expires, key)
// 	return nil
// }

// func Pong() string {
// 	return "PONG"
// }

// func Echo(commands []string) string {
// 	fmt.Println(commands)
// 	fmt.Println(strings.Join(commands, " "))
// 	return strings.Join(commands, " ")
// }

// func Exists(key string, mp map[string]string) string { // TODO: should return int
// 	_, ok := mp[key]
// 	if ok {
// 		return "1"
// 	}
// 	return "0"
// }

// func Keys(pattern string, mp map[string]string) string { // TODO: for now pattern is not used
// 	i := 1
// 	str := ""
// 	for key, _ := range mp {
// 		str += strconv.Itoa(i) + ")\n" + key
// 		i++
// 		if i != len(mp) {
// 			str += "\n"
// 		}
// 	}
// 	return str
// }

// func Dbsize(mp map[string]string) string { //TODO: should return int
// 	return strconv.Itoa(len(mp))
// }

// func isKeyExpired(key string, expires map[string]int64) bool {
// 	_, ok := expires[key]
// 	if !ok {
// 		return false
// 	}
// 	if time.Now().Unix() > expires[key] {
// 		return true
// 	}
// 	return false
// }
