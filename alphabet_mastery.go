package sprint

func AlphabetMastery(n int) string {

	const alphabet = "abcdefghijklmnopqrstuvwxyz"

	// If n is greater than the length of the alphabet, adjust n to be the length of the alphabet
	if n > len(alphabet) {
		n = len(alphabet)
	}

	return alphabet[:n]

}