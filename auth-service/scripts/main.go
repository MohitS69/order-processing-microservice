package main

import "fmt"

func main() {
	var opt int
	fmt.Println("Press 1 for generating the keys")
	fmt.Println("Press 2 for hosting the keys in the public folder")
	fmt.Scan(&opt)
	switch opt {
	case 1:
		GenerateRsaKeys()
	case 2:
		HostPublicKeysLocally()
	default:
		fmt.Println("Invalid option")
	}
}
