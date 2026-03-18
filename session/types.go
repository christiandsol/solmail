package types

import (
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"time"
)

type Attachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
}

type Address struct {
	Name    string
	Mailbox string
	Host    string
}

type Email struct {
	SeqNum      uint32         `json:"seq_num"`
	Subject     string         `json:"subject"`
	From        []imap.Address `json:"from"`
	To          []imap.Address `json:"to"`
	CC          []imap.Address `json:"cc"`
	Date        time.Time      `json:"date"`
	Body        string         `json:"body"`
	Attachments []Attachment   `json:"attachments"`
}

type MessageRequest struct {
	Start uint32
	Stop  uint32
}
