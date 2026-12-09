package main

import (
	"flag"
	"fmt"
	"runtime"
)

func main() {
	showVersion := flag.Bool("version", false, "print agent version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("Sentinel Agent dev (%s/%s)\n", runtime.GOOS, runtime.GOARCH)
		return
	}

	fmt.Println("Sentinel Agent foundation")
	fmt.Println("No remote-control commands are enabled in this scaffold.")
}
