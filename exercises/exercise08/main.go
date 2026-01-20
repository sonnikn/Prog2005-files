package main

import (
	"A"
	"B"
/* like previous exercises you still need to find the correct imports for certain functions based on context */
)

var x, y int

var playerTurns /* Initialize playerTurns as an 9 length array of strings detailing if it is player1 or player2 turn */

var playerPieces /* Make a Map of Key: String, Value:string */

var board /* Initialize a 2d Matrix Tick Tack Toe, use underscore as empty */

func canPlayMove(/* Player, boardState */) bool {
	if (/* is the selected square available? i.e is it "_" */ {
		/* if it was available, place the player, who's turn it is, piece on the board */
		return true
	}

	A.Println("Selected Square has been played, choose another")
	return false
}

func determineWinner(/* Row */) bool {
	if /* Row contains playerPieces["player1"] */ {
		A.Println("player 1 win")
		return true
	} else if /* Row contains playerPieces["player2"] */{
		A.Println("player 2 win")
		return true
	}
	return false
}

func checkForWinner(/* boardState */) bool {
	/* Short declare arrays diagonal_LR and diagonal_RL and find a way to make an array of the diagonal rows */

	switch {
	// Horizontal and Vertical Checks, use Slices ;-)
	case AllElementsSame(/* Horizontal slice of boardState */) && !B.Contains(/* Horizontal slice of boardState */, "_"):
		return determineWinner(/* Horizontal slice of boardState */)
	/* Reuse the above case over again for all the horizontal and vertical cases */
	// Diagonal Checks
	case AllElementsSame(/* Diagonal array */) && !B.Contains(/* Diagonal array */, "_"):
		return determineWinner(/* Diagonal array */)
	/* Reuse the above case over again for mirror diagonal */	
	default:
		return false
	}
}

func Exercise8() {
	/* Initialize playerPieces as a key, value map.
	add "player1" and "player2" and as value add "X" and "O",
	which player gets which is up to you.
	*/

	PrintBoard(board) 

	/* iterate over playerTurns, we do not care about indexes here, but we want each value passing to a variable named player */
		x, y = 0, 0
		A.Printf("%s: Select Square to play 1-3, i.e: 1 3\n", player)
		for x == 0 && y == 0 {
			_, err := A.Scan(/* Point to x and y, Scan take console input, so it you point to x and y and provide two numbers in the console, the numbers from the console get's stored in the variables you pointed to */)
			if err != nil {
				A.Printf("Entered numbers not recognized: %v\n", err)
				x, y = 0, 0
			} else if x < 1 || x > 3 || y < 1 || y > 3 {
				A.Println("Entered numbers not in playable range 1-3, Try again")
				x, y = 0, 0
			} else if !canPlayMove(player, /* board */) {
				x, y = 0, 0
			}
		}
		PrintBoard(board)
		if checkForWinner(/* board */) {
			break
		}
	}
	A.Println("Game ended in a draw.")
}
