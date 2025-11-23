package modules

import (
	"demo-thread/src/handleerror"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gammazero/workerpool"
)

// Sample code of workerpool
func SampleWorker() {
	demoList := []string{"Hello", "World", "Here", "These", "are", "demo", "response"}

	pool := workerpool.New(2)
	out := make(chan string)
	var wg sync.WaitGroup

	wg.Go(func() {
		for data := range out {
			fmt.Println("Recieved data : ", data)
		}
	})

	for _, item := range demoList {
		pool.Submit(func() {
			time.Sleep(time.Second)
			out <- item
		})
	}

	pool.StopWait()
	close(out)
	wg.Wait()
}

// This code was written using workerpool library
func DirTraversal(entryPath string) []string {
	dirList := []string{entryPath}
	fileList := []string{}

	pool := workerpool.New(10)
	var mut sync.Mutex

	for len(dirList) > 0 {
		newList := []string{}
		var wg sync.WaitGroup

		for _, item := range dirList {
			path := item

			wg.Add(1)
			pool.Submit(func() {
				defer wg.Done()

				entries, err := os.ReadDir(path)
				handleerror.Handler(err)

				for _, entry := range entries {
					mut.Lock()
					fp := filepath.Join(path, string(filepath.Separator), entry.Name())
					if entry.IsDir() {
						newList = append(newList, fp)
					} else {
						fileList = append(fileList, fp)
					}
					mut.Unlock()
				}
			})
		}
		wg.Wait()
		dirList = newList
	}
	pool.StopWait()

	return fileList
}
