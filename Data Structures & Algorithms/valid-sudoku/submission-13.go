// isValidSudoku reports whether board is a valid Sudoku position.
// Empty cells are marked with '.'.
//
// It keeps three maps of seen digits:
//   - rows, keyed by row index 0..len(board)-1
//   - cols, keyed by column index 0..len(board)-1
//   - boxes, keyed by the 3x3 box a cell belongs to
//
// A cell at (r, c) belongs to box (r/3, c/3).
//
// For each non-empty cell, it checks whether the digit has already
// been seen in that row, column or box. If it has, it returns false;
// otherwise it records the digit and continues. It returns true if
// no duplicate is found.
func isValidSudoku(board [][]byte) bool {
	R, C := len(board), len(board[0])
	rows := map[int][]byte{}
	cols := map[int][]byte{}
	boxes := map[int][]byte{}

	for r := range R {
		for c := range C {
			cell := board[r][c]

			if cell == '.' {
				continue
			}

			for _, v := range rows[r] {
				if v == cell {
					return false
				} 
			}
			rows[r] = append(rows[r], cell)

			for _, v := range cols[c] {
				if v == cell {
					return false
				}
			}
			cols[c] = append(cols[c], cell)

			// key := fmt.Sprintf("%v,%v", (r / 3) , (c / 3))
			key := (r / 3) * 3 + (c / 3)
			for _, v := range boxes[key] {
				if v == cell {
					return false
				}
			}
			boxes[key] = append(boxes[key], cell)
		}
	}

	return true
}