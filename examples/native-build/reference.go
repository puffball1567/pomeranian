// Independent Go logic used by the hosted native-build smoke matrix.
package main

import (
	"fmt"
	"os"
)

func sum() int64 {
	values := [4]int64{3, 7, 11, 21}
	var total int64
	for _, value := range values {
		total += value
	}
	return total
}

type point struct{ x, y int64 }

func (p point) total() int64  { return p.x + p.y }
func twice(value int64) int64 { return value * 2 }

func snapshots() (int64, bool) {
	input := [2]string{"hello", "world"}
	owner := struct{ rows [2]string }{input}
	saved := owner.rows
	owner.rows = [2]string{"changed", ""}
	return 42, input == saved && owner.rows[0] == "changed"
}

func main() {
	if len(os.Args) != 2 {
		os.Exit(1)
	}
	var result int64
	switch os.Args[1] {
	case "quickstart":
		result = sum()
	case "modules":
		result = twice((point{10, 11}).total())
	case "native-strings":
		var valid bool
		result, valid = snapshots()
		if !valid {
			os.Exit(1)
		}
	case "stdin-character":
		var input [1]byte
		count, _ := os.Stdin.Read(input[:])
		result = -1
		if count == 1 {
			result = int64(input[0])
		}
		fmt.Fprintln(os.Stderr, "character read")
	case "exit-seven":
		os.Exit(7)
	case "project-override":
		result = 73
	case "emitted-library":
		result = int64(41) + int64(1)
		if result != twice(21) {
			os.Exit(1)
		}
	default:
		os.Exit(1)
	}
	fmt.Println(result)
}
