package modules

import (
	"demo-thread/src/filetype"
	"demo-thread/src/handleerror"
	"os"
	"path/filepath"
	"sync"
)

// Entry represents a discovered filesystem entry.
type Entry struct {
	Name string
	Type filetype.FileType
}

// DirTraversalBFS_4Workers does BFS traversal using at most 4 worker goroutines.
// It returns the list of file paths encountered (order is BFS-level aggregated).
func DirTraversalBFS_4Workers(start string) []string {
	const MaxWorkers = 10

	// final list of files discovered
	var fileList []string

	// current level directories to process (start with the root)
	curLevel := []string{start}

	// Continue until no directories are left at current level
	for len(curLevel) > 0 {
		// nextLevel will collect directories discovered while processing curLevel
		var nextLevel []string

		// channels for this level
		work := make(chan string)
		out := make(chan Entry)

		// WaitGroup counts how many directories we have dispatched to workers.
		var wg sync.WaitGroup

		// Start a bounded number of worker goroutines (<= MaxWorkers).
		// We may start fewer than MaxWorkers when there are fewer dirs than workers.
		workerCount := MaxWorkers
		if len(curLevel) < workerCount {
			workerCount = len(curLevel)
		}
		// Start worker goroutines (bounded)
		for i := 0; i < workerCount; i++ {
			go func() {
				for dir := range work {
					// read entries in this directory and send Entry into out channel
					readDir(dir, out)
					// one directory processed -> mark done
					wg.Done()
				}
			}()
		}

		// Collector goroutine for this level: drains out channel and aggregates
		// into nextLevel and fileList. Only this goroutine mutates nextLevel/fileList,
		// so no additional locking required.
		collectorDone := make(chan struct{})
		go func() {
			for e := range out {
				if e.Type == filetype.DIR {
					nextLevel = append(nextLevel, e.Name)
				} else {
					fileList = append(fileList, e.Name)
				}
			}
			close(collectorDone)
		}()

		// Dispatch all directories of the current level to the workers
		for _, d := range curLevel {
			wg.Add(1)
			work <- d
		}

		// we've sent all work for this level
		close(work)

		// When all directories of this level are processed, close out so collector finishes.
		go func() {
			wg.Wait()
			close(out)
		}()

		// Wait until collector has drained all outputs for this level
		<-collectorDone

		// Move to next level
		curLevel = nextLevel
	}

	return fileList
}

// readDir reads a directory and sends each entry to out (dir entries are classified).
// It intentionally does not modify shared state except by writing to the out channel.
func readDir(target string, out chan<- Entry) {
	entries, err := os.ReadDir(target)
	handleerror.Handler(err) // keep your project-specific handler

	for _, entry := range entries {
		fp := filepath.Join(target, entry.Name())
		if entry.IsDir() {
			out <- Entry{Name: fp, Type: filetype.DIR}
		} else {
			out <- Entry{Name: fp, Type: filetype.FILE}
		}
	}
}
