package main

import /* Package A, B */

func main() {
	/* Short declare the variables x1 and y here*/
	A.Printf("x1 is of type %T\n", x1)
	A.Printf("y is of type %T\n", y)

	x2 := T(x1)
	A.Printf("x2 is of type %T: %d\n", x2, x2)

	s := T(y)
	A.Printf("s is of type %T\n", s)

	v := B.Sqrt(T(x2*x2 + y*y))
	A.Println(v)
	z := T(v)
	A.Println(x2, y, z)
}
