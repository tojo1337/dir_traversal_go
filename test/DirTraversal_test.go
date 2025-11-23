package test

import (
	"demo-thread/src/modules"
	"fmt"
	"testing"
)

func TestDirTraversal(t *testing.T) {
	entryPath := "/home/tojo/Documents"
	fileList1 := modules.DirTraversalBFS_4Workers(entryPath)
	fileList2 := modules.DirTraversal(entryPath)
	fileList3 := modules.SingleDirTrav(entryPath)

	if len(fileList1) != len(fileList2) || len(fileList3) != len(fileList1) || len(fileList3) != len(fileList2) {
		fmt.Println("Algo 1 produces : ", len(fileList1))
		fmt.Println("Algo 2 produces : ", len(fileList2))
		fmt.Println("Algo 3 produces : ", len(fileList3))
		t.Fail()
	}
}
