package piscine

func Abort(a, b, c, d, e int) int {
	arr := []int{a, b, c, d, e}

	for r := 0; r < len(arr)-1; r++ {
		for j := 0; j < len(arr)-r-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
	return arr[1]
}
