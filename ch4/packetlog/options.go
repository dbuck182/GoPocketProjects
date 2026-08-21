package packetlog

import "io"

// Option defines a functional option to our logger.

type Option func(*Logger)

func WithOutput(output io.Writer) Option {
	return func(lgr *Logger) {
		lgr.output = output
	}
}

func WithOutputType(outputType OutputType) Option {
	return func(lgr *Logger) {
		lgr.outputType = outputType
	}
}
