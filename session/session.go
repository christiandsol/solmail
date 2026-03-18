package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/christiandsol/solmail/imap_utils"
	"github.com/christiandsol/solmail/types"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"log"
	"net/http"
	"os"
	"strconv"
)

type Session struct {
	Mailbox *imap.SelectData
	C       *imapclient.Client
}

func (s *Session) invalidSession() bool {
	return s.Mailbox == nil || s.C == nil
}

func (s *Session) getMessages(
	seqSet imap.SeqSet,
) ([]*types.Email, error) {
	fetchOptions := &imap.FetchOptions{
		Envelope: true,
		BodySection: []*imap.FetchItemBodySection{
			{},
		},
	}

	messages, err := s.C.Fetch(seqSet, fetchOptions).Collect()
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Failed to messages")
	}

	var emails []*types.Email
	for _, msg := range messages {
		email, err := imap_utils.NewEmail(msg)
		if err != nil {
			return nil, err
		}
		emails = append(emails, &email)
	}
	return emails, err
}

func Connect(s *Session) (*imapclient.Client, error) {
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
	log.Println("Logged in!")

	s.C = c
	return c, err
}

func FetchInbox(s *Session) error {
	if s.C == nil {
		panic("[PANIC] client session is nil")
	}
	mailbox, err := s.C.Select("INBOX", nil).Wait()
	if err != nil {
		err := errors.New("[ERROR] Failed to select inbox")
		return err
	}
	s.Mailbox = mailbox
	return nil
}

func (s *Session) GetMessages(
	request types.MessageRequest,
) ([]*types.Email, error) {
	if s.invalidSession() {
		panic(fmt.Sprintf("[PANIC] Attempting to retrieve message data from nil objects: mailbox: %v, imapclient: %v", s.Mailbox, s.C))
	}
	if request.Stop == 0 {
		request.Stop = s.Mailbox.NumMessages
	}
	if request.Stop > s.Mailbox.NumMessages || request.Start >= request.Stop {
		panic(fmt.Sprintf("[PANIC] Start and stop values: (%v, %v) out of range", request.Start, request.Stop))
	}
	var seqSet imap.SeqSet
	seqSet.AddRange(request.Start, request.Stop)

	emails, err := s.getMessages(seqSet)
	if err != nil {
		return emails, fmt.Errorf("[ERROR] Get messages failed\n")
	}
	return emails, err
}

func (s *Session) FetchMessageSlice(w http.ResponseWriter, r *http.Request) {
	startStr := r.URL.Query().Get("start")
	stopStr := r.URL.Query().Get("stop")
	var startInt int
	var stopInt int
	var start uint32
	var stop uint32
	var err error
	if startStr != "" {
		startInt, err = strconv.Atoi(startStr)
		if err != nil || startInt < 0 {
			http.Error(w, "Invalid start value", http.StatusBadRequest)
			return
		}
		start = uint32(startInt)
	}
	if stopStr != "" {
		stopInt, err = strconv.Atoi(stopStr)
		if err != nil || stopInt < 0 {
			http.Error(w, "Invalid stop value", http.StatusBadRequest)
			return
		}
		stop = uint32(stopInt)
	}

	fmt.Printf("Start: %v, stop: %v", start, stop)
	request := types.MessageRequest{
		Start: start,
		Stop:  stop,
	}
	emails, err := s.GetMessages(request)
	if err != nil {
		panic("[PANIC] Error getting messages")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(emails)
}
