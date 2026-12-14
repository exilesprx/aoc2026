// Package utils provides utility functions for the application.
package utils

import (
	"bufio"
	"os"
)

type LineScanner struct {
	*bufio.Scanner
	file *os.File
}

func (s *LineScanner) Close() error {
	if s == nil || s.file == nil {
		return nil
	}
	return s.file.Close()
}

func ReadLines(f string) (*LineScanner, error) {
	file, err := os.Open(f)
	if err != nil {
		return nil, err
	}

	return &LineScanner{Scanner: bufio.NewScanner(file), file: file}, nil
}
