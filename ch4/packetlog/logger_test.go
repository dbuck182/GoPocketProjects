package packetlog_test

import (
	"learngo-pockets/logger/packetlog"
	"testing"
)

type testWriter struct {
	contents string
}

// Write implements the io.Writer interface.
func (tw *testWriter) Write(p []byte) (n int, err error) {
	tw.contents = tw.contents + string(p)
	return len(p), nil
}

const (
	debugMessage = "Why write I still all one, ever the same,"
	infoMessage  = "And keep invention in a noted weed,"
	errorMessage = "That every word doth almost tell my name,"
)

func TestLogger_DebugfInfofErrorf(t *testing.T) {
	type testCase struct {
		level    packetlog.Level
		expected string
	}

	tt := map[string]testCase{
		"debug": {
			level: packetlog.LevelDebug,
			expected: debugMessage + "\n" +
				infoMessage + "\n" +
				errorMessage + "\n",
		},
		"info": {level: packetlog.LevelInfo,
			expected: infoMessage + "\n" + errorMessage + "\n"},
		"error": {level: packetlog.LevelError,
			expected: errorMessage + "\n",
		},
	}

	for name, tc := range tt {
		t.Run(name, func(t *testing.T) {
			tw := &testWriter{}

			testedLogger := packetlog.New(tc.level, packetlog.WithOutput(tw))

			testedLogger.Debugf(debugMessage)
			testedLogger.Infof(infoMessage)
			testedLogger.Errorf(errorMessage)

			if tw.contents != tc.expected {
				t.Errorf("invalid contents, expected %q, got %q",
					tc.expected, tw.contents)
			}
		})
	}
}
