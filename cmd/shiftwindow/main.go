package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/1260124186-cc/shift-window-cli-20260815/internal/domain"
	"github.com/1260124186-cc/shift-window-cli-20260815/internal/service"
	"github.com/1260124186-cc/shift-window-cli-20260815/internal/store"
	"github.com/1260124186-cc/shift-window-cli-20260815/internal/transport"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("shiftwindow", flag.ContinueOnError)
	flags.SetOutput(stderr)
	inputPath := flags.String("input", "", "path to a booking request JSON file")
	if err := flags.Parse(args); err != nil {
		return 2
	}

	input := stdin
	var file *os.File
	var err error
	if *inputPath != "" {
		file, err = os.Open(*inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "open input: %v\n", err)
			return 2
		}
		defer file.Close()
		input = file
	}

	request, err := transport.DecodeRequest(input)
	if err != nil {
		fmt.Fprintf(stderr, "invalid request: %v\n", err)
		return 2
	}

	scheduler := service.NewScheduler(store.NewMemoryRepository(), time.Now)
	confirmation, err := scheduler.Submit(context.Background(), request)
	if err != nil {
		if errors.Is(err, domain.ErrSlotTaken) {
			fmt.Fprintln(stderr, "booking rejected: requested window overlaps an existing booking")
			return 1
		}
		fmt.Fprintf(stderr, "booking rejected: %v\n", err)
		return 1
	}

	if err := transport.EncodeConfirmation(stdout, confirmation); err != nil {
		fmt.Fprintf(stderr, "write response: %v\n", err)
		return 1
	}
	return 0
}
