func isValidSudoku(board [][]byte) bool {
/*
	- Keep a maps of `rows`, `cols`, `boxes`
	- Each map holds all values within each of rows, cols and boxes
	- All the values with the maps, must be unique across these maps
	- Iterate over the sudoku board and insert the values into its corresponding row, col or box
	- rows and cols keys start from 0..len(board) - 1
	- boxes are a bit unique
	- they also go from 0...len(board) - 1 but to calculate the corresponding box thatthe cell belongs to requires a bit of math
	- For each cell we calculate its corresponding box as follows (r , c) -> [(r % 3), c // 3], 
	- Before insertion into a row, col or box we check uniqueness. If value has already been seen then we return false otherwise we keep moving on until we are done iterating. 
	- Return true if no collision occurred. 

*/

	R, C := len(board), len(board[0])
	rows := map[int][]byte{}
	cols := map[int][]byte{}
	boxes := map[string][]byte{}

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

			key := string(fmt.Sprintf("%v,%v", (r / 3), (c / 3)))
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