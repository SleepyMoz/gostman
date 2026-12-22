package main

import (
	"errors"
	"flag"
	"strconv"
	"strings"
	"time"

	"github.com/kunalgoesbyken/gostman/engine"
)

const noTimeoutWord = "none"

func durationFlag(flags *flag.FlagSet, target *time.Duration, name string, value time.Duration) {
	*target = value
	flags.Func(name, "", func(text string) error {
		parsed, err := time.ParseDuration(strings.TrimSpace(text))
		if err != nil {
			return errors.New("give a duration with a unit, such as 30s, 5m or 1h")
		}
		*target = parsed
		return nil
	})
}

type timeoutFlag int

func (t *timeoutFlag) String() string {
	if t != nil && *t == engine.NoTimeoutMs {
		return noTimeoutWord
	}
	return strconv.Itoa(int(*t))
}

func (t *timeoutFlag) Set(value string) error {
	text := strings.TrimSpace(value)
	if strings.EqualFold(text, noTimeoutWord) {
		*t = engine.NoTimeoutMs
		return nil
	}
	milliseconds, err := strconv.Atoi(text)
	if err != nil || milliseconds < 0 {
		return errors.New("give a number of milliseconds, zero or more, or " + noTimeoutWord)
	}
	*t = timeoutFlag(milliseconds)
	return nil
}

func (t timeoutFlag) duration() time.Duration {
	return time.Duration(t) * time.Millisecond
}
