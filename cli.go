package main

import (
	"github.com/hyduez/hackdash-ec/internal"
	"github.com/hyduez/hackdash-ec/server"
	"github.com/spf13/cobra"
)

var (
	port int
)

var rootCmd = &cobra.Command{
	Use:   "hackdash-ec",
	Short: "TUI Monitor to see What's going on Ecuador!",
	Long:  "hackdash-ec is a barebones implementation of what could be a TUI starter kit to Paulo's YSWS take-home project.",
	Run:   runHackdash,
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Run a ssh-server on your network",
	Long:  "You are gonna run a ssh session at :PORT (by default 2020)",
	Run:   serveHackdash,
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	serveCmd.Flags().IntVarP(&port, "port", "p", 2020, "set your own port")
	rootCmd.AddCommand(serveCmd)
}

func runHackdash(cmd *cobra.Command, _ []string) {
	internal.App()
}

func serveHackdash(cmd *cobra.Command, _ []string) {
	server.Wish(port)
}
