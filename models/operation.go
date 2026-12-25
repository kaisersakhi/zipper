package models

import (
	"regexp"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Status string

const (
	Requested     Status = "requested"
	NeedsFrontend Status = "needs_frontend"
	NeedsDecision Status = "needs_decision"
	Agreed        Status = "agreed"
	Building      Status = "building"
	Done          Status = "done"
)

var Statuses = []Status{Requested, NeedsFrontend, NeedsDecision, Agreed, Building, Done}

type Source string

const (
	Proposed Source = "proposed"
	Spec     Source = "spec"
)

// OperationIDPattern is resource.action in lowercase snake_case, such as orders.show.
const OperationIDPattern = `^[a-z][a-z0-9]*(_[a-z0-9]+)*\.[a-z][a-z0-9]*(_[a-z0-9]+)*$`

var operationID = regexp.MustCompile(OperationIDPattern)

// Operation is one resource.action of a project's API. A ticket is an
// operation that is not done yet, so endpoints and requests share one record.
// Key is the resource.action name agents use, unique within the project, and
// it is what JSON calls "id" because that is the id agents know...
type Operation struct {
	model.Model

	ID              int64             `json:"-"`
	ProjectID       int64             `json:"-"`
	Key             string            `json:"id"`
	Status          Status            `json:"status"`
	Method          *string           `json:"method"`
	Path            *string           `json:"path"`
	Summary         string            `json:"summary"`
	Context         string            `json:"context"`
	RequestSchema   *db.JSON[any]     `json:"request_schema"`
	ResponseSchema  *db.JSON[any]     `json:"response_schema"`
	ExampleResponse *db.JSON[any]     `json:"example_response"`
	Fields          db.JSON[[]string] `json:"fields"`
	Source          Source            `json:"source"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// Entry is the compact form of an operation, small enough that an agent can
// read the whole catalog at once.
type Entry struct {
	ID        string    `json:"id"`
	Status    Status    `json:"status"`
	Method    *string   `json:"method"`
	Path      *string   `json:"path"`
	Summary   string    `json:"summary"`
	Fields    []string  `json:"fields"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (o Operation) Entry() Entry {
	return Entry{ID: o.Key, Status: o.Status, Method: o.Method, Path: o.Path, Summary: o.Summary, Fields: o.Fields.V, CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt}
}

func (Operation) RouteKeyName() string { return "key" }

func IsOperationID(id string) bool {
	return operationID.MatchString(id)
}

// WaitingOn reports which role must act next on an operation in status.
func WaitingOn(status Status) Role {
	switch status {
	case Requested, Agreed:
		return Backend
	case NeedsFrontend:
		return Frontend
	case NeedsDecision:
		return Human
	}

	return ""
}

// CanHandOver reports whether role may move an operation to status through a
// comment. accept owns agreed, and mark_done owns done...
func CanHandOver(role Role, status Status) bool {
	switch role {
	case Frontend:
		return status == Requested
	case Backend:
		return status == NeedsFrontend
	case Human:
		return status == Requested || status == NeedsFrontend
	}

	return false
}

// FieldNames flattens every property name in a JSON Schema, at any depth, so
// an operation can be found by a field it returns.
func FieldNames(schema any) []string {
	var names []string
	collectFields(schema, &names)
	slices.Sort(names)

	return slices.Compact(names)
}

func collectFields(schema any, names *[]string) {
	node, ok := schema.(map[string]any)
	if !ok {
		return
	}

	if properties, ok := node["properties"].(map[string]any); ok {
		for name, property := range properties {
			*names = append(*names, name)
			collectFields(property, names)
		}
	}
	collectFields(node["items"], names)
}
