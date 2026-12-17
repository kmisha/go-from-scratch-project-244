package code

import "code/internal/parser"

// GenDiff compares two configuration files and formats their differences.
func GenDiff(filepath1, filepath2, format string) (string, error) {
	left, err := parser.Read(filepath1)
	if err != nil {
		return "", err
	}
	right, err := parser.Read(filepath2)
	if err != nil {
		return "", err
	}
	return render(compare(left, right), format)
}
