package tool

func UnloadMinutesOptions() []int { return []int{1, 5, 10, 30} }

func ValidUnloadMinutes(minutes int) bool {
	switch minutes {
	case 1, 5, 10, 30:
		return true
	}
	return false
}
