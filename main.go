package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

/*

File Format: dirnav.log

current_location (integer)
path1
path2
path3 <- path pointed to by current_location
.
.
pathN

File Format: dirnav.jrnl
path <- path issued by prevd or nextd

*/

const (
	E_OPEN  string = "Could not open %s: %w"
	E_READ  string = "Could not read from %s: %w"
	E_WRITE string = "Could not write to %s: %w"
	E_TRUNC string = "Could not truncate %s: %w"
	E_SEEK  string = "Could not seek to beginning of %s: %w"
)

func logLocation() string {
	return fmt.Sprintf("/tmp/dirnav%d.log", os.Getppid())
}

/*
* Logs the given path to dirnav.log.
*/
func log(path string) error {
	cleanedPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("Could not resolve absolute path: %w", err)
	}

	logFile, err := os.OpenFile(logLocation(), os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf(E_OPEN, logLocation(), err)
	}

	logContent, err := io.ReadAll(logFile)
	if err != nil {
		return fmt.Errorf(E_READ, logLocation(), err)
	}

	log := strings.Split(string(logContent), "\n")

	// if log is empty, add current index
	if len(log) == 1 && log[0] == "" {
		log = []string{"1", cleanedPath} // current index points to the current index IN THE ARRAY
	} else {
		currentIdx, err := strconv.ParseInt(log[0], 10, 32)
		if err != nil {
			return fmt.Errorf("Invalid log file: Could not read current history index: %w", err)
		}

		log = log[:currentIdx+1]                 // cull future history
		log = append(log, cleanedPath)           // add new path to the end
		log[0] = fmt.Sprintf("%d", currentIdx+1) // increment current location
	}

	err = logFile.Truncate(0)
	if err != nil {
		return fmt.Errorf(E_TRUNC, logLocation(), err)
	}

	_, err = logFile.Seek(0, 0)
	if err != nil {
		return fmt.Errorf(E_SEEK, logLocation(), err)
	}

	_, err = logFile.WriteString(strings.Join(log, "\n"))
	if err != nil {
		return fmt.Errorf(E_WRITE, logLocation(), err)
	}

	return nil
}

// Splits the last line out from the content
func SplitLast(content []byte) ([]byte, []byte) {
	pointer := len(content) - 1
	newlines := 0
	for pointer > -1 {
		if content[pointer] == '\n' {
			newlines += 1
		}

		if newlines == 2 {
			return content[:pointer+1], content[pointer+1:]
		}

		pointer -= 1
	}
	return []byte{}, content
}

// move one step forward or backward within the log file.
func move(forward bool) (string, error) {
	logFile, err := os.OpenFile(logLocation(), os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return "", fmt.Errorf(E_OPEN, logLocation(), err)
	}

	logContent, err := io.ReadAll(logFile)
	if err != nil {
		return "", fmt.Errorf(E_READ, logLocation(), err)
	}

	log := strings.Split(string(logContent), "\n")
	currentIdx, err := strconv.ParseInt(log[0], 10, 32)
	if err != nil {
		return "", fmt.Errorf("Invalid log file: Could not read current history index: %w", err)
	}

	if forward {
		currentIdx = min(int64(len(log))-1, currentIdx+1)
	} else {
		currentIdx = max(1, currentIdx-1)
	}
	currentPath := log[currentIdx]
	log[0] = fmt.Sprintf("%d", currentIdx)

	err = logFile.Truncate(0)
	if err != nil {
		return "", fmt.Errorf(E_TRUNC, logLocation(), err)
	}

	_, err = logFile.Seek(0, 0)
	if err != nil {
		return "", fmt.Errorf(E_SEEK, logLocation(), err)
	}

	_, err = logFile.WriteString(strings.Join(log, "\n"))
	if err != nil {
		return "", fmt.Errorf(E_WRITE, logLocation(), err)
	}

	return currentPath, nil
}

// go back one directory
func prevd() (string, error) {
	return move(false)
}

// go forward one directory
func nextd() (string, error) {
	return move(true)
}

func history() error {
	logFile, err := os.OpenFile(logLocation(), os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf(E_OPEN, logLocation(), err)
	}

	logContent, err := io.ReadAll(logFile)
	if err != nil {
		return fmt.Errorf(E_READ, logLocation(), err)
	}

	log := strings.Split(string(logContent), "\n")

	if len(log) == 1 && log[0] == "" {
		fmt.Println("Empty history.")
		return nil
	}

	currentIdx, err := strconv.ParseInt(log[0], 10, 32)
	if err != nil {
		return fmt.Errorf("Invalid log file: Could not read current history index: %w", err)
	}

	for idx, path := range log {
		if idx == 0 {
			continue
		}

		if int64(idx) == currentIdx {
			fmt.Printf("%d. %s\n", idx, path + " \033[93;1m<<\033[0m")
		} else {
			fmt.Printf("%d. %s\n", idx, path)
		}
	}

	return nil
}

const USAGE string = `USAGE: dirnav [-prevd|-nextd|-history|-log] [dir]
  dirnav is a directory navigation tool for augmenting cd.
`

const EXAMPLES string = `
EXAMPLES:

  dirnav -prevd
  dirnav -nextd
  dirnav -log '/home/Downloads/'
  dirnav -history
`

const USAGE_LOG = `USAGE: dirnav -log dir

where dir is the path to be added to dirnav's navigation history.
`

func main() {
	// three modes; log, prevd, nextd
	prevdFlag := flag.Bool("prevd", false, "navigate to the previous directory")
	nextdFlag := flag.Bool("nextd", false, "navigate to the previous directory visited by prevd")
	logFlag := flag.Bool("log", false, "Add path to the log. Users don't need to touch this.")
	historyFlag := flag.Bool("history", false, "display dirnav history")

	flag.Parse()

	if *prevdFlag {
		path, err := prevd()
		if err != nil {
			fmt.Fprintf(os.Stderr, err.Error())
			os.Exit(1)
		}
		fmt.Print(path)
		return
	} else if *nextdFlag {
		path, err := nextd()
		if err != nil {
			fmt.Fprintf(os.Stderr, err.Error())
			os.Exit(1)
		}
		fmt.Print(path)
		return
	} else if *logFlag {
		if len(flag.Args()) == 0 {
			fmt.Print(USAGE_LOG)
			os.Exit(1)
		}
		err := log(strings.Join(flag.Args(), " "))
		if err != nil {
			fmt.Fprintf(os.Stderr, err.Error())
			os.Exit(1)
		}
		return
	} else if *historyFlag {
		err := history()
		if err != nil {
			fmt.Fprintf(os.Stderr, err.Error())
			os.Exit(1)
		}
	} else {
		fmt.Println(USAGE)
		flag.PrintDefaults()
		fmt.Println(EXAMPLES)
	}
	os.Exit(0)
}
