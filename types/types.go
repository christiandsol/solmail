package types

import (
	"github.com/emersion/go-imap/v2"
	"time"
)

type Attachment struct {
	Filename    string
	ContentType string
	Size        int
}

type Email struct {
	SeqNum      uint32
	Subject     string
	From        []imap.Address
	To          []imap.Address
	CC          []imap.Address
	Date        time.Time
	Body        string
	Attachments []Attachment
}

type MessageRequest struct {
	Start uint32
	Stop  uint32
}
