package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
)

func WriteAOF(buf []byte, file *os.File) {
	buf = bytes.Trim(buf, "\x00")

	_, err := file.Write(buf)
	if err != nil {

		fmt.Println("Error writing to file", err)
	}
}

func dumpAOF(file *os.File) (error, map[string]string) {

	mp := map[string]string{}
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
		errApply, _ := ApplyCommand(command, mp)
		if errApply != nil {
			fmt.Println("error applying command:", command, errApply)
		}
		if err == io.EOF {
			break
		}
	}

	return nil, mp
}
