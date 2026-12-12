package handlers

import (
	"context"
	"errors"
	"strings"
)

const prefix = "decorated: "

var errCannotDecorate = errors.New("can't be decorated")

func readValue(ctx context.Context, input chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case data, ok := <-input:
		return data, ok
	}
}

func sendValue(ctx context.Context, output chan string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		data, ok := readValue(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(data, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(data, prefix) {
			data = prefix + data
		}

		if !sendValue(ctx, output, data) {
			return nil
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return nil
	}

	index := 0

	for {
		data, ok := readValue(ctx, input)
		if !ok {
			return nil
		}

		if !sendValue(ctx, outputs[index], data) {
			return nil
		}

		index = (index + 1) % len(outputs)
	}
}
