package piscine

func StringToIntSlince(str string) []int {
	result := []int
	for _, r := range str {
		result = append(result, int(r))
	}
	return result
}
