package telegram

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/notes"
)

type noteCreator func(context.Context, string, notes.CreateNoteRequest) (*notes.NoteResponse, error)

const noteUsage = "Use: /add_note TYPE Folder/Subfolder | Title\nTypes: buy_list, tasks_list, diary, links. On the next line, add diary text, a task description, or the required bookmark URL."

func parseNote(args string) (string, notes.CreateNoteRequest, error) {
	header, body, _ := strings.Cut(strings.TrimSpace(args), "\n")
	kind, rest, _ := strings.Cut(header, " ")
	path, title, _ := strings.Cut(rest, "|")
	path, title, body = strings.TrimSpace(path), strings.TrimSpace(title), strings.TrimSpace(body)
	req := notes.CreateNoteRequest{Type: kind, Title: title}
	if path == "" || title == "" || utf8.RuneCountInString(title) > 200 {
		return "", req, errors.New(noteUsage + "\nThe title must be 1-200 characters.")
	}
	switch kind {
	case notes.NoteTypeDiary:
		req.Content = body
	case notes.NoteTypeTasksList:
		if body != "" {
			req.Description = &body
		}
	case notes.NoteTypeLinks:
		link, description, _ := strings.Cut(body, "\n")
		req.URL = strings.TrimSpace(link)
		if req.URL == "" {
			return "", req, errors.New("put the bookmark's HTTP or HTTPS URL on the next line")
		}
		if description = strings.TrimSpace(description); description != "" {
			req.Description = &description
		}
	case notes.NoteTypeBuyList:
		if body != "" {
			return "", req, errors.New("a buy_list item takes a title only")
		}
	default:
		return "", req, errors.New(noteUsage)
	}
	return path, req, nil
}

func (c *Client) handleAddNote(ctx context.Context, args string, create noteCreator) error {
	path, req, err := parseNote(args)
	if err != nil {
		return c.Send(ctx, err.Error())
	}
	note, err := create(ctx, path, req)
	if err != nil {
		message := "Could not save the note. Check the command details and try again."
		if errors.Is(err, notes.ErrFolderPathNotFound) || errors.Is(err, notes.ErrFolderPathAmbiguous) || errors.Is(err, notes.ErrInvalidBookmarkURL) {
			message = err.Error()
		}
		return errors.Join(err, c.Send(ctx, message))
	}
	return c.Send(ctx, fmt.Sprintf("Saved %s note #%d in %s.", note.Type, note.ID, path))
}
