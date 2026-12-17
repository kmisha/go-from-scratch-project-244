package code_test

import (
	"os"
	"strings"
	"testing"

	"code"
	"github.com/stretchr/testify/require"
)

func TestFlat(t *testing.T) {
	expected, err := os.ReadFile("testdata/fixture/flat.txt")
	require.NoError(t, err)
	result, err := code.GenDiff("testdata/fixture/file1.json", "testdata/fixture/file2.json", "stylish")
	require.NoError(t, err)
	require.Equal(t, strings.TrimSuffix(string(expected), "\n"), result)
}

func TestNested(t *testing.T) {
	for _, ext := range []string{"json", "yaml"} {
		for format, file := range map[string]string{"stylish": "nested.txt", "plain": "plain.txt"} {
			t.Run(ext+"/"+format, func(t *testing.T) {
				expected, err := os.ReadFile("testdata/fixture/" + file)
				require.NoError(t, err)
				result, err := code.GenDiff("testdata/fixture/before."+ext, "testdata/fixture/after."+ext, format)
				require.NoError(t, err)
				require.Equal(t, strings.TrimSuffix(string(expected), "\n"), result)
			})
		}
	}
}

func TestErrors(t *testing.T) {
	valid := "testdata/fixture/file1.json"
	for _, path := range []string{"missing.json", "testdata/fixture/bad.json", "testdata/fixture/plain.txt"} {
		_, err := code.GenDiff(path, valid, "stylish")
		require.Error(t, err)
		_, err = code.GenDiff(valid, path, "stylish")
		require.Error(t, err)
	}
	_, err := code.GenDiff(valid, valid, "unknown")
	require.Error(t, err)
}
