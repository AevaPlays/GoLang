package sprint

func ReverseAlphabet(step int) string {

	const alphabet = "abcdefghijklmnopqrstuvwxyz"
	reversedAlphabet := ""

	if step <= 0 {

		step = 1
	}

	for i := len(alphabet) - 1; i >= 0; i -= step {
		reversedAlphabet += string(alphabet[i])
	}

	return reversedAlphabet

}