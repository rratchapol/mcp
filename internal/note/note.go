package note

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	MaxTitleLength   = 200
	MaxContentLength = 10_000
)

var (
	ErrIDRequired       = errors.New("id must be greater than zero")
	ErrTitleRequired    = errors.New("title is required")
	ErrTitleTooLong     = errors.New("title must be at most 200 characters")
	ErrContentTooLong   = errors.New("content must be at most 10000 characters")
	ErrNotFound         = errors.New("note not found")
	ErrNoFieldsToUpdate = errors.New("at least one field is required")
)

type Note struct {
	id      int64
	title   string
	content string
}

func New(
	title string,
	content string,
) (*Note, error) {
	if err := validateTitle(title); err != nil {
		return nil, err
	}

	if err := validateContent(content); err != nil {
		return nil, err
	}

	return &Note{
		title:   title,
		content: content,
	}, nil
}

func Restore(
	id int64,
	title string,
	content string,
) (*Note, error) {
	if id <= 0 {
		return nil, ErrIDRequired
	}

	restoredNote, err := New(title, content)
	if err != nil {
		return nil, err
	}

	restoredNote.id = id

	return restoredNote, nil
}

func (n Note) ID() int64 {
	return n.id
}

func (n Note) Title() string {
	return n.title
}

func (n Note) Content() string {
	return n.content
}

func (n Note) Summary() string {
	return fmt.Sprintf("[%d] %s: %s", n.id, n.title, n.content)
}

func (n *Note) Rename(newTitle string) error {
	if err := validateTitle(newTitle); err != nil {
		return err
	}

	n.title = newTitle
	return nil
}

func (n *Note) ChangeContent(newContent string) error {
	if err := validateContent(newContent); err != nil {
		return err
	}

	n.content = newContent
	return nil
}

func validateTitle(title string) error {
	if strings.TrimSpace(title) == "" {
		return ErrTitleRequired
	}

	if utf8.RuneCountInString(title) > MaxTitleLength {
		return ErrTitleTooLong
	}

	return nil
}

func validateContent(content string) error {
	if utf8.RuneCountInString(content) > MaxContentLength {
		return ErrContentTooLong
	}

	return nil
}
