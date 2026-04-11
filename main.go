package main

import (
	"os"

	"github.com/gologme/log"
)

func main() {
	log.EnableLevelsByNumber(4)
	if err := rootCmd.Execute(); err != nil {
		log.Error("CLI crashed", "error", err)
		os.Exit(1)
	}
}
