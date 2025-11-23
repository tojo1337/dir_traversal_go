package main

import (
	"demo-thread/src/modules"
	"fmt"
	"os"
)

func main() {
	pwd, _ := os.Getwd()
	// fileList := modules.DirTraversalBFS_4Workers(pwd)
	fileList := modules.SingleDirTrav(pwd)
	for _, data := range fileList {
		fmt.Println(data)
	}
}
