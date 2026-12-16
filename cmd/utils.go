package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func isInputFromPipe() bool {
	fi, _ := os.Stdin.Stat()
	return (fi.Mode() & os.ModeCharDevice) == 0
}

func getFile() (*os.File, error) {
	if flags.filepath == "" {
		return nil, errors.New("please provide an input file")
	}
	if !fileExists(flags.filepath) {
		return nil, errors.New("the file provided does not exist")
	}
	file, e := os.Open(flags.filepath)
	if e != nil {
		return nil, fmt.Errorf("unable to open file: %w", e)
	}
	return file, nil
}

func fileExists(path string) bool {
	info, e := os.Stat(path)
	if os.IsNotExist(e) {
		return false
	}
	return !info.IsDir()
}

// finish reports why the playground exited, if exitMessage says it failed,
// or else writes its results to out: stdout when they are to be printed,
// or nil.
func finish(exitMessage string, results []byte, out io.Writer) error {
	if exitMessage != "" {
		return errors.New(exitMessage)
	}
	if out == nil {
		return nil
	}
	_, err := out.Write(results)
	return err
}

// historyFile is where queries are kept between runs: $JQP_HISTFILE, or
// ~/.jqp_history. JQP_HISTFILE set but empty keeps none.
func historyFile() string {
	if path, ok := os.LookupEnv("JQP_HISTFILE"); ok {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".jqp_history")
}
