package main

import (
	"fmt"
	"os"
	"envdiff/internal/envdiff"

)

func main(){
	if len(os.Args) != 3{
		fmt.Fprintln(os.Stderr, "usage: envdiff LEFT.env RIGHT.env")
		// 0 means successful execution and 1,2 means some errors occured
		// and btw stderr has file descriptor 2
		os.Exit(2)
	}

	leftPath := os.Args[1]
	rightPath := os.Args[2]

	fmt.Println("left:",leftPath)
	fmt.Println("right:",rightPath)

	leftBytes, err := os.ReadFile(leftPath)
	if err != nil{
		fmt.Fprintln(os.Stderr, "error reading left file:", err)
		os.Exit(1)
	}

	rightBytes, err := os.ReadFile(rightPath)
	if err != nil{
		fmt.Fprintln(os.Stderr, "error reading right file:", err)
		os.Exit(1)
	}

	fmt.Println("left bytes:", len(leftBytes))
	fmt.Println("right bytes:", len(rightBytes))

	leftEnv, err := envdiff.Parse(string(leftBytes))
	if err != nil{
		fmt.Fprintln(os.Stderr, "error parsing left file:", err)
		os.Exit(1)
	}

	rightEnv, err := envdiff.Parse(string(rightBytes))
	if err != nil{
		fmt.Fprintln(os.Stderr, "error parsing right file:", err)
		os.Exit(1)
	}

	fmt.Println("left env:",leftEnv)
	fmt.Println("right env:",rightEnv)

	diff := envdiff.Compare(leftEnv, rightEnv)

	if diff.Empty() {
		fmt.Println("No differences")
		os.Exit(0)
	}

	printDiff(diff)
	os.Exit(1)

}

func printDiff(diff envdiff.Diff) {
	if len(diff.Added) > 0 {
		fmt.Println("Added:")
		for _, change := range diff.Added {
			fmt.Printf("  + %s=%s\n", change.Key, change.Right)
		}
		fmt.Println()
	}

	if len(diff.Removed) > 0 {
		fmt.Println("Removed:")
		for _, change := range diff.Removed {
			fmt.Printf("  - %s=%s\n", change.Key, change.Left)
		}
		fmt.Println()
	}

	if len(diff.Changed) > 0 {
		fmt.Println("Changed:")
		for _, change := range diff.Changed {
			fmt.Printf("  ~ %s\n", change.Key)
			fmt.Printf("    left:  %s\n", change.Left)
			fmt.Printf("    right: %s\n", change.Right)
		}
	}
}