package sprint

func TransposeMatrix(matrix [][]int) [][]int {
	if len(matrix) == 0 {
		return nil
	}

	numRows := len(matrix)
	numCols := len(matrix[0])
	
	transposed := make([][]int, numCols)
	for i := range transposed {
		transposed[i] = make([]int, numRows)
	}

	for i := 0; i < numRows; i++ {
		for j := 0; j < numCols; j++ {
			transposed[j][i] = matrix[i][j]
		}
	}

	return transposed
}
