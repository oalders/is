package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/oalders/is/attr"
	"github.com/oalders/is/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//nolint:unparam
func prependPath(path string) string {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	return filepath.Join(wd, path) + string(os.PathListSeparator) + os.Getenv("PATH")
}

//nolint:paralleltest,nolintlint
func TestKnownCmd(t *testing.T) {
	t.Setenv("PATH", prependPath("testdata/bin"))

	const command = "semver"
	type testableOS struct {
		Attr    string
		Error   bool
		Success bool
	}

	osTests := []testableOS{
		{attr.Name, false, true},
		{attr.Version, false, true},
		{"tmuxxx", false, false},
		{"tmuxxx", false, false},
	}

	if runtime.GOOS == "darwin" {
		osTests = append(osTests, testableOS{attr.Version, false, true})
	}

	for _, test := range osTests {
		ctx := &types.Context{
			Context: context.Background(),
			Debug:   true,
		}
		cmd := KnownCmd{}
		cmd.OS.Attr = test.Attr
		err := cmd.Run(ctx)
		name := fmt.Sprintf("%s err: %t success: %t", test.Attr, test.Error, test.Success)
		if test.Error {
			assert.Error(t, err, name)
		} else {
			assert.NoError(t, err, name)
		}
		if test.Success {
			assert.True(t, ctx.Success, name)
		} else {
			assert.False(t, ctx.Success, name)
		}
	}

	type testableCLI struct {
		Cmd     KnownCmd
		Error   bool
		Success bool
	}
	cliTests := []testableCLI{
		{KnownCmd{CLI: KnownCLI{
			Attr: attr.Version,
			Name: "gitzzz",
		}}, false, false},
		{KnownCmd{
			CLI: KnownCLI{
				Attr: attr.Version,
				Name: command,
			},
		}, false, true},
		{KnownCmd{
			CLI: KnownCLI{
				Attr:    attr.Version,
				Name:    command,
				Version: Version{Major: true},
			},
		}, false, true},
		{KnownCmd{CLI: KnownCLI{Attr: attr.Version, Name: command, Version: Version{
			Minor: true,
		}}}, false, true},
		{KnownCmd{CLI: KnownCLI{Attr: attr.Version, Name: command, Version: Version{
			Patch: true,
		}}}, false, true},
	}

	for _, test := range cliTests {
		ctx := &types.Context{
			Context: context.Background(),
			Debug:   true,
		}
		err := test.Cmd.Run(ctx)

		switch test.Error {
		case true:
			assert.Error(t, err)
		default:
			assert.NoError(t, err)
		}

		switch test.Success {
		case true:
			assert.True(t, ctx.Success)
		default:
			assert.False(t, ctx.Success)
		}
	}

	{
		ctx := &types.Context{
			Context: context.Background(),
			Debug:   true,
		}
		cmd := KnownCmd{}
		cmd.Arch.Attr = "arch"
		err := cmd.Run(ctx)
		assert.NoError(t, err)
		assert.True(t, ctx.Success, "success")
	}
}

func Test_getEnv(t *testing.T) {
	t.Run("regular environment variable", func(t *testing.T) {
		ctx := &types.Context{
			Context: context.Background(),
		}
		// Setup
		testVarName := "TEST_ENV_VAR"
		testValue := "test_value"
		t.Setenv(testVarName, testValue)

		// Test non-JSON retrieval
		value, err := getEnv(ctx, testVarName, false)
		require.True(t, ctx.Success)
		require.NoError(t, err)
		assert.Equal(t, testValue, value)
	})

	t.Run("path environment variable as JSON", func(t *testing.T) {
		ctx := &types.Context{
			Context: context.Background(),
		}
		// Setup
		pathValue := "/usr/bin:/usr/local/bin:/bin"
		t.Setenv(path, pathValue)

		// Test JSON retrieval
		value, err := getEnv(ctx, path, true)
		require.NoError(t, err)
		assert.Contains(t, value, "/usr/bin")
		assert.Contains(t, value, "/usr/local/bin")
		assert.Contains(t, value, "/bin")

		// Verify it's valid JSON
		assert.True(t, strings.HasPrefix(value, "["))
		assert.True(t, strings.HasSuffix(value, "]"))
	})

	t.Run("manpath environment variable as JSON", func(t *testing.T) {
		ctx := &types.Context{
			Context: context.Background(),
		}
		// Setup
		manpathValue := "/usr/share/man:/usr/local/share/man"
		t.Setenv(manpath, manpathValue)

		// Test JSON retrieval
		value, err := getEnv(ctx, manpath, true)
		require.NoError(t, err)
		assert.Contains(t, value, "/usr/share/man")
		assert.Contains(t, value, "/usr/local/share/man")

		// Verify it's valid JSON
		assert.True(t, strings.HasPrefix(value, "["))
		assert.True(t, strings.HasSuffix(value, "]"))
	})

	t.Run("non-path variable as JSON returns empty array", func(t *testing.T) {
		ctx := &types.Context{
			Context: context.Background(),
		}
		// Setup
		testVarName := "REGULAR_VAR"
		testValue := "something"
		t.Setenv(testVarName, testValue)

		// Test JSON retrieval for non-path/manpath variable
		value, err := getEnv(ctx, testVarName, true)
		require.NoError(t, err)
		assert.Equal(t, "[\n    \"something\"\n]", strings.TrimSpace(value))
	})

	t.Run("non-existent variable", func(t *testing.T) { //nolint:paralleltest,nolintlint
		ctx := &types.Context{
			Context: context.Background(),
		}
		// Test non-existent variable with non-JSON mode
		value, err := getEnv(ctx, "NON_EXISTENT_VAR", false)
		require.NoError(t, err)
		assert.Equal(t, "", value)

		// Test non-existent variable with JSON mode
		value, err = getEnv(ctx, "NON_EXISTENT_VAR", true)
		require.NoError(t, err)
		assert.Equal(t, "null", strings.TrimSpace(value))
		require.False(t, ctx.Success)
	})
}

func captureEnvSummary(t *testing.T, asJSON, showSecrets bool) string {
	t.Helper()
	t.Setenv("TEST_VAR", "test_value")
	t.Setenv("TEST_API_TOKEN", "hunter2")
	t.Setenv("PATH", "/usr/bin:/usr/local/bin")

	ctx := &types.Context{
		Context: context.Background(),
	}
	originalStdout := os.Stdout
	r, w, err := os.Pipe() //nolint:varnamelen
	require.NoError(t, err)
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = originalStdout })

	done := make(chan error)
	go func() {
		summaryErr := envSummary(ctx, asJSON, false, showSecrets)
		w.Close() // unblocks io.Copy below
		done <- summaryErr
	}()

	var output strings.Builder
	_, err = io.Copy(&output, r)
	require.NoError(t, err)
	require.NoError(t, <-done)

	assert.True(t, ctx.Success)
	return output.String()
}

func Test_envSummary(t *testing.T) { //nolint:paralleltest // captureEnvSummary uses t.Setenv
	t.Run("tabular output", func(t *testing.T) { //nolint:paralleltest
		output := captureEnvSummary(t, false, false)
		assert.Contains(t, output, "TEST_VAR")
		assert.Contains(t, output, "test_value")
		assert.NotContains(t, output, "hunter2")
		assert.Regexp(t, `(?m)TEST_API_TOKEN.*\[REDACTED\]`, output)
		assert.Contains(t, output, "PATH")
	})

	t.Run("JSON output redacts secrets", func(t *testing.T) { //nolint:paralleltest
		output := captureEnvSummary(t, true, false)
		assert.NotContains(t, output, "hunter2")
		var m map[string]any
		require.NoError(t, json.Unmarshal([]byte(output), &m))
		assert.Equal(t, "[REDACTED]", m["TEST_API_TOKEN"])
	})

	t.Run("JSON output with secrets shown", func(t *testing.T) { //nolint:paralleltest
		output := captureEnvSummary(t, true, true)
		assert.Contains(t, output, "TEST_VAR")
		assert.Contains(t, output, "test_value")
		assert.Contains(t, output, "hunter2")
		assert.Contains(t, output, "PATH")
		assert.Contains(t, output, "/usr/bin")
	})
}

func TestMarkdown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		headers  []string
		rows     [][]string
		expected string
	}{
		{
			name:     "empty input",
			headers:  []string{},
			rows:     [][]string{},
			expected: "|  |\n|\n",
		},
		{
			name:    "single header, no rows",
			headers: []string{"Header"},
			rows:    [][]string{},
			expected: "| Header |\n" +
				"|---|\n",
		},
		{
			name:    "multiple headers, no rows",
			headers: []string{"Header1", "Header2", "Header3"},
			rows:    [][]string{},
			expected: "| Header1 | Header2 | Header3 |\n" +
				"|---|---|---|\n",
		},
		{
			name:    "with data rows",
			headers: []string{"Name", "Value"},
			rows: [][]string{
				{"key1", "value1"},
				{"key2", "value2"},
			},
			expected: "| Name | Value |\n" +
				"|---|---|\n" +
				"| key1 | value1 |\n" +
				"| key2 | value2 |\n",
		},
		{
			name:    "with newlines in data",
			headers: []string{"Name", "Value"},
			rows: [][]string{
				{"key1", "line1\nline2"},
				{"key2", "value2"},
			},
			expected: "| Name | Value |\n" +
				"|---|---|\n" +
				"| key1 | line1<br>line2 |\n" +
				"| key2 | value2 |\n",
		},
		{
			name:    "pipes and HTML in table cells",
			headers: []string{"Name", "Value"},
			rows: [][]string{
				{"DEMO", "a|b"},
				{"BACKSLASH", `a\|b`},
				{"HTML", "<b>x</b>"},
				{"a|b", "one & two<br>\n&lt;three&gt;"},
			},
			expected: "| Name | Value |\n" +
				"|---|---|\n" +
				"| DEMO | a\\|b |\n" +
				`| BACKSLASH | a\\\|b |` + "\n" +
				"| HTML | &lt;b&gt;x&lt;/b&gt; |\n" +
				"| a\\|b | one &amp; two&lt;br&gt;<br>&amp;lt;three&amp;gt; |\n",
		},
		{
			name:    "escaped headers and multiline values",
			headers: []string{"A|B", "<Value>"},
			rows:    [][]string{{"key", "one\r\ntwo\rthree"}},
			expected: "| A\\|B | &lt;Value&gt; |\n" +
				"|---|---|\n" +
				"| key | one<br>two<br>three |\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := markdown(tt.headers, tt.rows)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToJSONEscapesControlCharacters(t *testing.T) {
	t.Parallel()

	value := "a\x7fb\u0080c\u009bd\u009fe😀"
	result, err := toJSON([]string{value})
	require.NoError(t, err)
	assert.Contains(t, result, `a\u007fb\u0080c\u009bd\u009fe😀`)

	var decoded []string
	require.NoError(t, json.Unmarshal([]byte(result), &decoded))
	assert.Equal(t, []string{value}, decoded)
}

func TestTabularSanitizesCells(t *testing.T) {
	t.Parallel()

	const dirty = "\x1b[31m\x07"
	for _, asMarkdown := range []bool{false, true} {
		result := tabular(
			[]string{dirty + "h1", dirty + "h2"},
			[][]string{{dirty + "a1", dirty + "a2"}, {dirty + "b1", dirty + "b2"}},
			asMarkdown,
		)
		for _, cell := range []string{"h1", "h2", "a1", "a2", "b1", "b2"} {
			assert.Contains(t, result, "[31m"+cell, "markdown: %t", asMarkdown)
		}
		// ESC isn't checked, as lipgloss may add its own when colour is forced.
		assert.NotContains(t, result, "\x07", "markdown: %t", asMarkdown)
	}
}
