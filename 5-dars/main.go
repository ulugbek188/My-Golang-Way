// about the map data structure
// map[KeyType]ValueType

package main

import "fmt"

func main() {

	statuses := make(map[string]int)

	//add values ​​to map:
	statuses["pending"] = 0
	statuses["inited"] = 1
	statuses["running"] = 2
	statuses["timedout"] = 3
	statuses["successful"] = 4
	statuses["failed"] = 5

	// read values from map:
	var successfulStatus = statuses["successful"]
	fmt.Println(successfulStatus)

	// remove one element from map:
	delete(statuses, "timedout")
}
