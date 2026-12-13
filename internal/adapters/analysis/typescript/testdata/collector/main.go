package main

import (
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "collect" {
		os.Exit(2)
	}
	executable, err := os.Executable()
	if err != nil {
		os.Exit(2)
	}
	directory := filepath.Dir(executable)
	if frames, err := os.ReadFile(filepath.Join(directory, "frames.ndjson")); err == nil {
		if _, err := os.Stdout.Write(frames); err != nil {
			os.Exit(2)
		}
	}
	if code, err := os.ReadFile(filepath.Join(directory, "exit.code")); err == nil && len(code) > 0 {
		os.Exit(int(code[0] - '0'))
	}
	if _, err := os.Stat(filepath.Join(directory, "block.fifo")); err == nil {
		block(filepath.Join(directory, "block.fifo"))
	}
}

func block(path string) {
	fifo, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		os.Exit(2)
	}
	defer func() {
		if err := fifo.Close(); err != nil {
			os.Exit(2)
		}
	}()
	buffer := make([]byte, 1)
	if _, err := fifo.Read(buffer); err != nil {
		os.Exit(2)
	}
}
