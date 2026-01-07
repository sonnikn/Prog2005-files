package main

import "multipackage/directory1"
import "multipackage/directory2"

func main() {

	package1.DoStuff()
	package2.DoStuff()

}
