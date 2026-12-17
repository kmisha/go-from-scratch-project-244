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
	for _, pair := range [][2]string{{"json", "json"}, {"yaml", "yml"}, {"json", "yml"}} {
		result, err := code.GenDiff("testdata/fixture/file1."+pair[0], "testdata/fixture/file2."+pair[1], "stylish")
		require.NoError(t, err)
		require.Equal(t, strings.TrimSuffix(string(expected), "\n"), result)
	}
}

func TestNested(t *testing.T) {
	for _, ext := range []string{"json", "yaml"} {
		for format, file := range map[string]string{"": "nested.txt", "stylish": "nested.txt", "plain": "plain.txt"} {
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

func TestJSON(t *testing.T) {
	expected := `{"diff":[
 {"key":"db","type":"nested","oldValue":null,"newValue":null,"children":[
 {"key":"debug","type":"removed","oldValue":true,"newValue":null},
 {"key":"host","type":"changed","oldValue":"localhost","newValue":"example.com"},
 {"key":"port","type":"unchanged","oldValue":80,"newValue":80},
 {"key":"timeout","type":"added","oldValue":null,"newValue":10}]},
 {"key":"new","type":"added","oldValue":null,"newValue":{"key":false}},
 {"key":"obsolete","type":"removed","oldValue":{"key":null},"newValue":null},
 {"key":"same","type":"unchanged","oldValue":null,"newValue":null}
 ]}`
	for _, ext := range []string{"json", "yaml"} {
		t.Run(ext, func(t *testing.T) {
			result, err := code.GenDiff("testdata/fixture/before."+ext, "testdata/fixture/after."+ext, code.JSON)
			require.NoError(t, err)
			require.JSONEq(t, expected, result)
		})
	}
}
