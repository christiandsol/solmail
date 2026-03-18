package imap_utils

import (
	"bytes"
	"fmt"
	"io"

	"github.com/christiandsol/solmail/types"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message/mail"
)

// ===== UTILITIES ======
// TODO: Possibly add options parameter for flexibility

func NewEmail(msg *imapclient.FetchMessageBuffer) (types.Email, error) {
	if msg.Envelope == nil {
		panic("[PANIC] msg.Envelope is nil, fix options")
	}

	var body string
	var attachments []types.Attachment
	for _, buf := range msg.BodySection {
		body, attachments = ParseBody(buf.Bytes)
	}
	email := types.Email{
		SeqNum:      msg.SeqNum,
		Subject:     msg.Envelope.Subject,
		From:        msg.Envelope.From,
		To:          msg.Envelope.To,
		Date:        msg.Envelope.Date,
		Body:        body,
		Attachments: attachments,
	}
	return email, nil
}

func printBody(body []imapclient.FetchBodySectionBuffer) {
	for _, buf := range body {
		r, err := mail.CreateReader(bytes.NewReader(buf.Bytes))
		if err != nil {
			fmt.Printf("error parsing email: %v\n", err)
			continue
		}

		for {
			part, err := r.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				break
			}

			switch h := part.Header.(type) {
			case *mail.InlineHeader:
				contentType, _, _ := h.ContentType()
				if contentType == "text/plain" {
					body, _ := io.ReadAll(part.Body)
					fmt.Println(string(body))
				}
			}
		}
	}
}

func PrintMessages(messages []*imapclient.FetchMessageBuffer) {
	for _, msg := range messages {
		fmt.Printf("[%v] %s — from: %s\n",
			msg.Envelope.Date.Format("Jan 02"),
			msg.Envelope.Subject,
			msg.Envelope.From[0].Addr(),
		)
		printBody(msg.BodySection)
	}
}

func PrintSubjects(messages []*imapclient.FetchMessageBuffer) {
	for _, msg := range messages {
		fmt.Printf("SUBJECT: %v\n", msg.Envelope.Subject)
	}
}
