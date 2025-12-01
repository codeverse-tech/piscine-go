package piscine

func TrimAtoi(s string) int {
	sign := 1
	found := false
	n := 0
	for _, r := range s {
		if r == '-' && !found {
			sign = -1
		}
		if r >= '0' && r <= '9' {
			found = true
			n = n*10 + int(r-'0')
		}
	}
	return n * sign
}
