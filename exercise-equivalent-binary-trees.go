package main

import (
	"fmt"
	"golang.org/x/tour/tree"
)

// Walk walks the tree t sending all values
// from the tree to the channel ch.
func Walk(t *tree.Tree, ch chan int) {
	if t == nil {
		return
	}
	Walk(t.Left, ch)
	ch <- t.Value
	Walk(t.Right, ch)
}

// Same determines whether the trees
// t1 and t2 contain the same values.
func Same(t1, t2 *tree.Tree) bool {
    ch1 := make(chan int)
    ch2 := make(chan int)

    go func() {
        Walk(t1, ch1)
        close(ch1)
    }()
    go func() {
        Walk(t2, ch2)
        close(ch2)
    }()

	same := true
	for {
		v1, ok1 := <-ch1
		v2, ok2 := <-ch2
		if !ok1 && !ok2 {
			return same
		}
		if ok1 != ok2 || (ok1 && v1 != v2) {
			same = false
		}
	}
}

func main() {
	// Call Walk() function
	t := tree.New(1)
	ch := make(chan int)
	go func() {
		Walk(t, ch)
		close(ch)
	}()
	for n := range ch {
		fmt.Println(n)
	}

       // Call Same() function
       fmt.Println("tree1 eq tree1 = ", Same(tree.New(1), tree.New(1)))
       fmt.Println("tree1 eq tree2 = ", Same(tree.New(1), tree.New(2)))
}
