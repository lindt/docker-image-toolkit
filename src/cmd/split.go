/*
Copyright © 2025 Manitaro
*/
package cmd

// splitByDelimiter splits args on delimiter without appending to the input
// slice. A trailing delimiter yields an empty final segment, matching a
// command line such as "cmd --".
func splitByDelimiter(values []string, delimiter string) [][]string {
	var result [][]string
	start := 0
	for index := 0; index <= len(values); index++ {
		if index == len(values) || values[index] == delimiter {
			result = append(result, values[start:index])
			start = index + 1
		}
	}
	return result
}
