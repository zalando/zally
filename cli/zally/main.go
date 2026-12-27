package main

import (
	"fmt"
	"io"
	"os"

	"github.com/urfave/cli"
	"github.com/zalando/zally/cli/zally/domain"
)

func main() {
	os.Exit(run(os.Args, os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	app := CreateApp()
	app.Writer = stdout
	app.ErrWriter = stderr

	errorWriter := stdout
	app.Before = func(c *cli.Context) error {
		if c.String("format") == "json" {
			errorWriter = stderr
		}
		return nil
	}

	err := app.Run(args)
	if err != nil {
		fmt.Fprintln(errorWriter, err)
		if aerr, ok := err.(domain.Error); ok {
			return aerr.Code()
		}
		panic("no error code defined")
	}
	return 0
}
