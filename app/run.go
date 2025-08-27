package main

import (
	"flag"
	"fmt"

	"github.com/thevillage/villageplaning/core"
)

// Run cronjob commands
// 1. Sync Emails to SendPulse Mailing List
// Command: ./run -command=sync_mailing_list
func main() {
	var command string
	flag.StringVar(&command, "command", "", "command to run")
	flag.Parse()
	fmt.Println("command:", command)

	if command == "sync_mailing_list" {
		core.SyncMailingList()
	}
}