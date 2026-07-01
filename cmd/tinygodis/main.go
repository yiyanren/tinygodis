//go:build linux

package main

import (
	"flag"
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"runtime"
	"strconv"

	"github.com/yiyanren/tinygodis/internal/app/tinygodis"
)

var buildTime string

func printBanner(port int) {
	if buildTime == "" {
		buildTime = "dev"
	}

	fmt.Printf(`
                                     
 _____ _         _____       _ _     
|_   _|_|___ _ _|   __|___ _| |_|___ 
  | | | |   | | |  |  | . | . | |_ -|
  |_| |_|_|_|_  |_____|___|___|_|___|
            |___|                    

TinyGodis %d bit (%s/%s)
Port: %d, Pid: %d
Build: %s
`,
	strconv.IntSize, runtime.GOARCH, runtime.GOOS,
	port, os.Getpid(),
	buildTime)
}

func main() {
	var path string
	var debug bool

	flag.StringVar(&path, "conf", tinygodis.DefaultConfigFileName, "config file path.")
	flag.BoolVar(&debug, "debug", false, "run with debug mode.")
	flag.Parse()

	if err := tinygodis.Bootstrap(path); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "bootstrap error: %v\n", err)
		os.Exit(1)
	}

	printBanner(tinygodis.Port())

	if debug {
		go func() {
			_ = http.ListenAndServe(":6060", nil)
		}()
	}

	tinygodis.Run()
}
