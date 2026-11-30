//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"testing"
)

func Test047StepRetainedInCoreButHiddenInChoice(t *testing.T) {
	s := sampleSnow("step")
	if _, err := SnowCompute(s); err != nil {
		t.Fatalf("existing step math should not be deleted: %v", err)
	}
}
