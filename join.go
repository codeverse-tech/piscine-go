package piscine

func Join(strs []string, sep string) string {
	var result string
	for i, s := range strs {
		result += s
		if i < len(strs)-1 {
			result += sep
		}
	}
	return result
}
