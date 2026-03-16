package imap_utils

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message/mail"
)

func Connect() (*imapclient.Client, error) {
	c, err := imapclient.DialTLS("imap.gmail.com:993", nil)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
		err = errors.New("[ERROR] Failed to connect")
		return nil, err
	}

	log.Println("Connected")
	if err := c.Login(os.Getenv("IMAP_USER"), os.Getenv("IMAP_PASSWORD")).Wait(); err != nil {
		defer c.Close()
		log.Fatalf("failed to login: %v", err)
		err = errors.New("[ERROR] Failed to connect")
		return nil, err
	}

	c.Login(os.Getenv("IMAP_USER"), os.Getenv("IMAP_PASSWORD")).Wait()

	log.Println("Logged in!")

	return c, err
}

func FetchInbox(c *imapclient.Client) (*imap.SelectData, error) {
	mailbox, err := c.Select("INBOX", nil).Wait()
	if err != nil {
		defer c.Close()
		err := errors.New("[ERROR] Failed to select inbox")
		return nil, err
	}
	return mailbox, err
}

func LastNMessages(n uint32, mailbox *imap.SelectData, c *imapclient.Client) ([]*imapclient.FetchMessageBuffer, error) {
	if n < 1 {
		panic(fmt.Sprintf("Integer value: %v less than 1", n))
	}
	var seqSet imap.SeqSet
	seqSet.AddRange(mailbox.NumMessages-n, mailbox.NumMessages)
	fetchOptions := &imap.FetchOptions{
		Envelope: true,
		BodySection: []*imap.FetchItemBodySection{
			{},
		},
	}

	messages, err := c.Fetch(seqSet, fetchOptions).Collect()
	if err != nil {
		return messages, fmt.Errorf("[ERROR] Failed to get last: %v messages", n)
	}
	return messages, err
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
