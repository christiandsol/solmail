
import (
	"github.com/christiandsol/solmail/imap_utils"
)

type Session struct {
	Mailbox *imap.SelectData
	C       *imapclient.Client
}

func (s *types.Session) invalidSession() {
	return s.Mailbox == nil || types.Session.C == nil
}

func (s *types.Session) getMessages(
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
		email, err := newEmail(msg)
		if err != nil {
			return nil, err
		}
		fmt.Printf("[DEBUG] Body: %v", email.Body)
		emails = append(emails, &email)
	}
	return emails, err
}
