package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	fmt.Println("Listening on port :6379")

	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println(err)
		return
	}

	// Listen for connections
	conn, err := l.Accept()
	if err != nil {
		fmt.Println(err)
		return
	}

	defer conn.Close()

	file, err := os.OpenFile("logs.aof", os.O_APPEND|os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("error opening a new file", err)
		return
	}

	err, mp := dumpAOF(file)
	fmt.Println("MAP", mp)
	connection_done := false
	for {
		buf := make([]byte, 1024)
		_, err := conn.Read(buf)
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Println("error reading from client: ", err.Error())
			os.Exit(1)
		}

		if !connection_done {
			conn.Write([]byte("+OK\r\n"))
			connection_done = true
			continue
		}

		command := Parse(buf)
		if command[0] != "COMMAND" {
			err, res := ApplyCommand(command, mp)
			if err != nil {
				conn.Write([]byte(err.Error()))
			} else {
				if command[0] == "DEL" || command[0] == "SET" {
					WriteAOF(buf, file)
				}
				res = "+" + res + "\r\n"
				conn.Write([]byte(res))
			}
		}

	}
}
