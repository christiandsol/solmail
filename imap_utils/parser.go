package imap_utils

import (
	"bytes"
	"io"

	"github.com/christiandsol/solmail/types"
	gmmail "github.com/emersion/go-message/mail"
)

func ParseBody(buf []byte) (string, []types.Attachment) {
	r, err := gmmail.CreateReader(bytes.NewReader(buf))
	if err != nil {
		return "", nil
	}

	var body string
	var attachments []types.Attachment

	for {
		part, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}

		switch h := part.Header.(type) {
		case *gmmail.InlineHeader:
			contentType, _, _ := h.ContentType()
			if contentType == "text/plain" {
				b, _ := io.ReadAll(part.Body)
				body = string(b)
			}
		case *gmmail.AttachmentHeader:
			filename, _ := h.Filename()
			contentType, _, _ := h.ContentType()
			data, _ := io.ReadAll(part.Body)
			attachments = append(attachments, types.Attachment{
				Filename:    filename,
				ContentType: contentType,
				Size:        len(data),
			})
		}
	}

	return body, attachments
}
