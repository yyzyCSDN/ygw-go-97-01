package seq

func ReverseOrder(line []string) []string {
	out := make([]string, 0, len(line))
	for i := len(line) - 1; i >= 0; i-- {
		out = append(out, line[i])
	}
	return out
}

func Position(line []string, id string) int {
	for i, item := range line {
		if item == id {
			return i
		}
	}
	return -1
}

func IsValidReverseOrder(line []string, order []string) bool {
	if len(order) < 2 {
		return true
	}
	for i := 1; i < len(order); i++ {
		prev := Position(line, order[i-1])
		cur := Position(line, order[i])
		if prev < 0 || cur < 0 || cur >= prev {
			return false
		}
	}
	return true
}
