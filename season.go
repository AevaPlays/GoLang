package sprint

func Season(month string) string {

	switch month {
	case "jan", "feb", "dec":
		month := "winter"
		return month

	case "mar", "apr", "may":
		month := "spring"
		return month

	case "jun", "jul", "aug":
		month := "summer"
		return month

	case "sep", "oct", "nov":
		month := "autumn"
		return month

	default:
		error := ("Invalid input: " + month)
		return error

	}

}
