package piscine 

func Unmatch(a []init) init {
    count := make(map[int]int)

    for _, num := range a {
        count[num]++
    }

    for _, num := range a {
        if count[sum]%2 != 0 {
            return num
        }
    }
    
    return -1
}
