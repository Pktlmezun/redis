package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func isNewLine(l int, buf []byte) bool {
	if l+1 >= len(buf) {
		return false
	}
	if buf[l] == 13 && buf[l+1] == 10 {
		return true
	}
	return false
}

func isDollarSign(l int, buf []byte) bool {
	if l < len(buf) && buf[l] == 36 {
		return true
	}
	return false
}

func Parse(buf []byte) []string {
	var size int = 0
	if buf[0] == 42 {
		size = int(buf[1]) - 48
	}
	command := make([]string, size)

	l := 2 // pointer in buf
	for i := 0; i < size; i++ {
		if !isNewLine(l, buf) { // \r\n$
			// TODO: error
		}
		l += 2
		if !isDollarSign(l, buf) {
			// TODO: error
		}
		l += 1
		str_len := 0
		for l < len(buf) && buf[l] >= '0' && buf[l] <= '9' {
			str_len = 10*str_len + int(buf[l]) - 48
			l++
		}
		if !isNewLine(l, buf) { // \r\n$
			// TODO: error
		}
		l += 2
		command[i] = string(buf[l : l+str_len])
		l += str_len
	}
	return command
}

func ApplyCommand(args []string, r *RedisDB) (error, string) {
	method := strings.ToUpper(args[0])
	switch method {
	case "GET":
		if len(args) != 2 {
			return errors.New("Get command should have len 2"), ""
		}
		return nil, r.Get(args[1])
	case "SET":
		if len(args) <= 2 {
			return errors.New("error: wrong number of arguments for 'set' command"), ""
		}
		key := args[1]
		value := args[2]
		ttl := int64(0)

		for i := 3; i < len(args); i++ {
			args[i] = strings.ToUpper(args[i])
			if args[i] == "EX" {
				if i+1 >= len(args) {
					return errors.New("error: EX requires an argument after it"), ""
				}
				sec, err := strconv.Atoi(args[i+1])
				if err != nil {
					return errors.New("error: EX requires an integer as its argument"), ""
				}
				ttl = int64(sec)
				i++
			} else if args[i] == "PX" {
				if i+1 >= len(args) {
					return errors.New("error: PX requires an argument after it"), ""
				}
				ms, err := strconv.Atoi(args[i+1])
				if err != nil {
					return errors.New("error: PX requires an integer as its argument"), ""
				}
				ttl = int64(ms / 1000)
				i++
			} else {
				fmt.Println(args[i])
				return errors.New("error: Unknown argument for set command"), ""
			}
		}
		r.Set(key, value, ttl)
		return nil, "OK"
	case "DEL":
		if len(args) != 2 {
			return errors.New("Del command should have len 2"), ""
		}
		error := r.Del(args[1])
		if error != nil {
			return error, ""
		}
		return nil, "OK"
	case "PING":
		return nil, r.Pong()
	case "ECHO":
		if len(args) != 2 {
			return errors.New("error: wrong number of arguments for 'echo' command"), ""
		}
		return nil, r.Echo(args[1:])
	case "EXISTS":
		if len(args) != 2 {
			return errors.New("error: wrong number of arguments for 'exists' command"), ""
		}
		return nil, r.Exists(args[1])
	case "KEYS":
		if len(args) != 2 {
			return errors.New("error: wrong number of arguments for 'keys' command"), ""
		}
		fmt.Println(r.Keys(args[1]))
		return nil, r.Keys(args[1])
	case "DBSIZE":
		if len(args) != 1 {
			return errors.New("error: wrong number of arguments for 'dbsize' command"), ""
		}
		return nil, r.Dbsize()
	default:
		return errors.New("Unknown command"), ""
	}
}
