package piscine

func Capitalize(s string) string {
	r := []rune(s)
	start := true

	for i := 0; i < len(r); i++ {
		if (r[i] >= 'a' && r[i] <= 'z') || (r[i] >= 'A' && r[i] <= 'Z') || (r[i] >= '0' && r[i] <= '9') {
			if start {
				if r[i] >= 'a' && r[i] <= 'z' {
					r[i] = r[i] - 32
				}
				start = false
			} else {
				if r[i] >= 'A' && r[i] <= 'Z' {
					r[i] = r[i] + 32
				}
			}
		} else {
			start = true
		}
	}

	return string(r)
}
