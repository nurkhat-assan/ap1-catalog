package loan

const MaxDays = 30

func ValidatePeriod(days int) (bool, string) {
	if days < 0 {
		return false, "Days can't be negative"
	}
	if days == 0 {
		return false, "At least 1 day needs"
	}
	if days > MaxDays {
		return false, "Days can't be more than 30 days"
	}
	return true, "ok"
}
