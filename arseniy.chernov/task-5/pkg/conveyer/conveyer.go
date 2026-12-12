package conveyer

import (
	"context"
	"errors"
)

var errChanNotFound = errors.New("chan not found")

const undefined = "undefined"

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) getChannel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputChannel := c.getChannel(input)
	outputChannel := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := make([]chan string, 0, len(inputs))

	for _, input := range inputs {
		inputChannels = append(inputChannels, c.getChannel(input))
	}

	outputChannel := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputChannel := c.getChannel(input)
	outputChannels := make([]chan string, 0, len(outputs))

	for _, output := range outputs {
		outputChannels = append(outputChannels, c.getChannel(output))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Send(input string, data string) error {
	channel, ok := c.channels[input]
	if !ok {
		return errChanNotFound
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, ok := c.channels[output]
	if !ok {
		return "", errChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return data, nil
}
