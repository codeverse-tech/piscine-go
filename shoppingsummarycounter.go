package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	word := ""
	for r := 0; r < len(str); r++ {
		if str[r] == ' ' {
			summary[word]++
		} else {
			word += string(str[r])
		}
	}
	summary[word]++
	return summary
}
