package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errChanNotFound = errors.New("chan not found")
	errStopped      = errors.New("conveyer stopped")
	errAlreadyRun   = errors.New("conveyer already run")
)

const undefined = "undefined"

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	done     chan struct{}
	mu       sync.RWMutex
	started  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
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

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyRun
	}

	c.started = true
	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errorsChannel := make(chan error, 1)
	var wg sync.WaitGroup

	for _, handler := range c.handlers {
		wg.Add(1)

		go func(fn func(context.Context) error) {
			defer wg.Done()

			err := fn(ctx)
			if err != nil {
				select {
				case errorsChannel <- err:
				default:
				}
			}
		}(handler)
	}

	var err error

	select {
	case <-ctx.Done():
		err = ctx.Err()
	case err = <-errorsChannel:
	}

	close(c.done)
	cancel()
	wg.Wait()

	c.mu.Lock()
	for _, channel := range c.channels {
		close(channel)
	}
	c.mu.Unlock()

	return err
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, ok := c.channels[input]
	if !ok {
		return errChanNotFound
	}

	select {
	case <-c.done:
		return errStopped
	default:
	}

	select {
	case <-c.done:
		return errStopped
	case channel <- data:
	}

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
