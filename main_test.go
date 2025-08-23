package main

import (
	"testing"

	"go.uber.org/goleak"
)

func TestCases(t *testing.T) {
	t.Run("Before1_25", func(t *testing.T) {
		defer goleak.VerifyNone(t)

		Before1_25()
	})

	t.Run("After1_25", func(t *testing.T) {
		defer goleak.VerifyNone(t)

		After1_25()
	})
}
