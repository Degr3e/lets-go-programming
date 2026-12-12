package conveyer

import (
	"context"
	"sync"
	"sync/atomic"
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	done     chan struct{}
	mutex    sync.RWMutex
	started  atomic.Bool
	closed   bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		done:     make(chan struct{}),
		mutex:    sync.RWMutex{},
		started:  atomic.Bool{},
		closed:   false,
	}
}

func (c *Conveyer) getChannel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}

func (c *Conveyer) getChannels(names []string) []chan string {
	channels := make([]chan string, len(names))

	for i, name := range names {
		channels[i] = c.getChannel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	inputChan := c.getChannel(input)
	outputChan := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChans := c.getChannels(inputs)
	outputChan := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inputChan := c.getChannel(input)
	outputChans := c.getChannels(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}
