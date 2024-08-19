package sprint

import (
    "strconv"
    "strings"
)

func EightQueensSolver() string {
    var solutions []string
    var board [8]int

    var solve func(row int)
    solve = func(row int) {
        if row == 8 {
            // Convert board to string representation
            var sb strings.Builder
            for i := 0; i < 8; i++ {
                sb.WriteString(strconv.Itoa(board[i] + 1))
            }
            solutions = append(solutions, sb.String())
            return
        }

        for col := 0; col < 8; col++ {
            if isValid(row, col, board) {
                board[row] = col
                solve(row + 1)
                // No need to undo the move since `board` is overwritten directly
            }
        }
    }

    solve(0)

    // Join all solutions into a single string with each solution on a new line
    return strings.Join(solutions, "\n")
}

// isValid checks if placing a queen at (row, col) is valid
func isValid(row, col int, board [8]int) bool {
    for i := 0; i < row; i++ {
        if board[i] == col || // Same column
            board[i] - i == col - row || // Same major diagonal
            board[i] + i == col + row { // Same minor diagonal
            return false
        }
    }
    return true
}