package main

import (
	"io"
	"log/slog"
	"net"
	"os"
	"strings"
)

func handleConnection(conn net.Conn, redisDB *RedisDB, file *os.File, logger *slog.Logger) {
	defer conn.Close()
	connection_done := false
	for {
		buf := make([]byte, 1024)
		_, err := conn.Read(buf)
		if err != nil {
			if err == io.EOF {
				break
			}
			logger.Error("error reading from client: ",
				"err", err,
			)
			continue
		}

		if !connection_done {
			conn.Write([]byte("+OK\r\n"))
			connection_done = true
			continue
		}

		command := Parse(buf)
		if command[0] != "COMMAND" {
			err, res := ApplyCommand(command, redisDB)
			if err != nil {
				conn.Write([]byte(err.Error()))
			} else {
				method := strings.ToUpper(command[0])
				if method == "DEL" || method == "SET" {
					WriteAOF(buf, file)
				}
				res = "+" + res + "\r\n"
				conn.Write([]byte(res))
			}
		}
	}
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	logger.Info("Listening on port :6379")
	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	file, err := os.OpenFile("logs.aof", os.O_APPEND|os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		logger.Error("failed to open logs.aof file",
			"err", err,
		)
		os.Exit(1)
	}

	redisDB := NewRedisDB(file)
	dumpAOF(file, redisDB)
	logger.Info("Uploaded map content", "mp", redisDB.mp, "expires: ", redisDB.expires)

	for {
		conn, err := l.Accept()
		if err != nil {
			logger.Error(err.Error())
			os.Exit(1)
		}
		go handleConnection(conn, redisDB, file, logger)
	}

}
