package cmd

import (
	"fmt"
	"io"
	"os"
)

func errMissing(flag string) error {
	return fmt.Errorf("required flag missing: %s", flag)
}

func ioErr() io.Writer { return os.Stderr }
