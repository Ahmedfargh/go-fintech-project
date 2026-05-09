package main

import (
	"go-tech/cmd"
	Config "go-tech/internals/Config"
	os "os"
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--migrate" {
		cmd.Migrate()
		return
	}
	Config.LoadEnv()
	Config.ConnectDatabase()
	println("Hello, World!")
}
