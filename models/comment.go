package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type CommentKind string

const (
	PlainComment CommentKind = "comment"
	Proposal     CommentKind = "proposal"
)

// Comment is one entry in an operation's thread. Status is set when the
// comment handed the turn to another role.
type Comment struct {
	model.Model

	ID             int64         `json:"id"`
	OperationID    string        `json:"operation_id"`
	AuthorRole     Role          `json:"author_role"`
	Kind           CommentKind   `json:"kind"`
	Body           string        `json:"body"`
	Status         *Status       `json:"status"`
	ProposedSchema *db.JSON[any] `json:"proposed_schema"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}
