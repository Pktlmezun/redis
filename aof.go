package main

import (
	"bufio"
	"bytes"
	"io"
	"log/slog"
	"os"
)

func WriteAOF(buf []byte, file *os.File) {
	buf = bytes.Trim(buf, "\x00")
	_, err := file.Write(buf)
	if err != nil {
		slog.Error("faield writing to file", "err", err)
	}
	slog.Info("written to file", "command", buf)
}

func dumpAOF(file *os.File) (error, map[string]string) {
	mp := map[string]string{}
	expires := map[string]int64{}
	reader := bufio.NewReader(file)
	first := true
	var buf []byte
	var err error
	for {
		buf, err = reader.ReadBytes('*')
		if err != nil && err != io.EOF {
			break
		}
		if first {
			first = false
			continue
		}
		if len(buf) == 0 {
			break
		}
		if buf[0] != '*' {
			buf = append([]byte{'*'}, buf...)
		}
		if buf[len(buf)-1] == '*' {
			buf = buf[:len(buf)-1]
		}
		command := Parse([]byte(buf))
		errApply, _ := ApplyCommand(command, mp, expires)
		if errApply != nil {
			slog.Error("failed applying command: ", "command", command, "err", errApply)
		}
		if err == io.EOF {
			break
		}
	}

	return nil, mp
}
