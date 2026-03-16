package main

import (
	"github.com/christiandsol/solmail/imap_utils"
	"log"
	// "os"
)

func main() {
	c, err := imap_utils.Connect()
	defer c.Close()
	mailbox, err := imap_utils.FetchInbox(c)
	if err != nil {
		log.Fatalf("failed to select inbox: %v", err)
	}

	log.Printf("Inbox has %d messages", mailbox.NumMessages)

	messages, err := imap_utils.LastNMessages(10, mailbox, c)

	if err != nil {
		log.Fatalf("failed to select inbox: %v", err)
	}

	imap_utils.PrintMessages(messages)
}
