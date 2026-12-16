package main

import (
	"bufio"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWorkflowCommands checks that the command dropdown of the run-migration-test workflow lists every command.
func TestWorkflowCommands(t *testing.T) {
	t.Parallel()

	f, err := os.Open("../../../.github/workflows/run_migration_test.yml")
	require.NoError(t, err)
	defer func() { _ = f.Close() }()

	// the items of the first "options:" list, which is the one of the cmd input
	var options []string
	inOptions := false
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if !inOptions {
			inOptions = line == "options:"
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		item, ok := strings.CutPrefix(line, "- ")
		if !ok {
			break
		}
		options = append(options, item)
	}
	require.NoError(t, s.Err())

	assert.ElementsMatch(t, slices.Collect(maps.Keys(commands)), options,
		"add each command of main.go to the cmd options of .github/workflows/run_migration_test.yml")
}
