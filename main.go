package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const (
	eFlagStr = "e"
	iFlagStr = "i"
)

var (
	ErrNoTemplate = errors.New("template is required")
)

func main() {
	var eFlag, iFlag bool
	var template, path string

	flag.BoolVar(&eFlag, "e", false, "exact find: case sensetive")
	flag.BoolVar(&iFlag, "i", false, "exact find: not case sensetive")
	flag.StringVar(&template, "template", "", "template")
	flag.StringVar(&path, "path", "", "path to file")
	flag.Parse()

	flag, err := validateFlags(eFlag, iFlag)
	if err != nil {
		log.Fatal(err)
	}
	if template == "" {
		log.Fatal(ErrNoTemplate)
	}
	reader, err := fetchReader(path)
	if err != nil {
		log.Fatal(err)
	}
	lines, err := readLines(reader)
	if err != nil {
		log.Fatal(err)
	}
	for _, s := range res(lines, template, flag) {
		fmt.Println(s)
	}
}

func readLines(r io.Reader) ([]string, error) {
	in := bufio.NewReader(r)
	res := make([]string, 0)
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				line = strings.TrimSpace(line)
				res = append(res, line)
				break
			}
			return nil, err
		}
		line = strings.TrimSpace(line)
		res = append(res, line)
	}
	return res, nil
}

func res(lines []string, template string, flag string) []string {
	switch flag {
	case eFlagStr:
		return match(lines, template, optionE)
	case iFlagStr:
		return match(lines, template, optionI)
	}
	return nil
}

func match(lines []string, template string, matcher func(string, string) bool) []string {
	res := make([]string, 0)
	for _, line := range lines {
		if matcher(line, template) {
			res = append(res, line)
		}
	}
	return res
}

func optionE(line, template string) bool {
	return strings.Contains(line, template)
}

func optionI(line, template string) bool {
	lowLine := strings.ToLower(line)
	lowTemplate := strings.ToLower(template)
	return strings.Contains(lowLine, lowTemplate)
}

func validateFlags(e, i bool) (string, error) {
	if e && i {
		return "", errors.New("e and i can't be combined")
	}
	if !e && !i {
		e = true
	}
	if e {
		return "e", nil
	}
	return "i", nil
}

func fetchReader(path string) (io.Reader, error) {
	if path == "" {
		return os.Stdin, nil
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error to open file: ", err)
	}
	return file, nil
}
