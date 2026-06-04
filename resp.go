package main

import (
	"errors"
	"fmt"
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

func ApplyCommand(command []string, mp map[string]string, expires map[string]int64) (error, string) {
	method := strings.ToUpper(command[0])
	switch method {
	case "GET":
		if len(command) != 2 {
			return errors.New("Get command should have len 2"), ""
		}
		return nil, Get(command[1], mp, expires)
	case "SET":
		if len(command) != 3 {
			return errors.New("Set command should have len 3"), ""
		}
		Set(command[1], command[2], mp, expires)
		return nil, "OK"
	case "DEL":
		if len(command) != 2 {
			return errors.New("Del command should have len 2"), ""
		}
		error := Del(command[1], mp, expires)
		if error != nil {
			return error, ""
		}
		return nil, "OK"
	case "PING":
		return nil, Pong()
	case "ECHO":
		if len(command) != 2 {
			return errors.New("error: wrong number of arguments for 'echo' command"), ""
		}
		return nil, Echo(command[1:])
	case "EXISTS":
		if len(command) != 2 {
			return errors.New("error: wrong number of arguments for 'exists' command"), ""
		}
		return nil, Exists(command[1], mp)
	case "KEYS":
		if len(command) != 2 {
			return errors.New("error: wrong number of arguments for 'keys' command"), ""
		}
		fmt.Println(Keys(command[1], mp))
		return nil, Keys(command[1], mp)
	case "DBSIZE":
		if len(command) != 1 {
			return errors.New("error: wrong number of arguments for 'dbsize' command"), ""
		}
		return nil, Dbsize(mp)
	default:
		return errors.New("Unknown command"), ""
	}
}
