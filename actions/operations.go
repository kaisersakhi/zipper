package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Refusal is an error caused by the caller breaking a workflow rule, such as
// accepting an operation that is not waiting on the backend. Its message is
// written for the agent that made the call.
type Refusal string

func (r Refusal) Error() string { return string(r) }

type OperationRequest struct {
	ID              string
	Summary         string
	Context         string
	Method          *string
	Path            *string
	RequestSchema   any
	ResponseSchema  any
	ExampleResponse any
}

// RequestOperation files a new operation in requested. When the id already
// exists it returns the existing operation and false, so a second screen that
// needs the same thing joins the first request instead of duplicating it.
func RequestOperation(ctx context.Context, req OperationRequest) (models.Operation, bool, error) {
	op := models.Operation{
		ID:              req.ID,
		Status:          models.Requested,
		Method:          req.Method,
		Path:            req.Path,
		Summary:         req.Summary,
		Context:         req.Context,
		RequestSchema:   jsonOrNil(req.RequestSchema),
		ResponseSchema:  jsonOrNil(req.ResponseSchema),
		ExampleResponse: jsonOrNil(req.ExampleResponse),
		Fields:          db.NewJSON(models.FieldNames(req.ResponseSchema)),
		Source:          models.Proposed,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		return model.Create(ctx, &op)
	})
	if db.IsUniqueViolation(err) {
		existing, err := model.Find[models.Operation](ctx, req.ID)

		return existing, false, err
	}
	if err != nil {
		return models.Operation{}, false, fmt.Errorf("create operation %s: %w", req.ID, err)
	}

	return op, true, nil
}

// CommentOn adds to an operation's thread and, when status is given, hands
// the turn to the role that status waits on.
func CommentOn(ctx context.Context, role models.Role, id, body string, status *models.Status) (models.Comment, error) {
	comment := models.Comment{OperationID: id, AuthorRole: role, Kind: models.PlainComment, Body: body, Status: status}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		op, err := model.Query[models.Operation]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}

		if status != nil {
			if err := handOver(ctx, &op, role, *status); err != nil {
				return err
			}
		}

		return model.Create(ctx, &comment)
	})

	return comment, err
}

// Accept agrees the proposed shape, which commits the backend to building it.
func Accept(ctx context.Context, id string) (models.Operation, error) {
	var op models.Operation

	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if op, err = model.Query[models.Operation]().LockForUpdate().Find(ctx, id); err != nil {
			return err
		}

		if op.Status != models.Requested {
			return Refusal(fmt.Sprintf("%s is %s; only a requested operation can be accepted.", op.ID, op.Status))
		}

		if err := model.Update(ctx, &op, db.Values{"status": models.Agreed}); err != nil {
			return err
		}

		status := models.Agreed
		accepted := models.Comment{OperationID: id, AuthorRole: models.Backend, Kind: models.PlainComment, Body: "Accepted the proposed shape.", Status: &status}

		return model.Create(ctx, &accepted)
	})

	return op, err
}

// Thread returns an operation's comments, oldest first.
func Thread(ctx context.Context, id string) ([]models.Comment, error) {
	return model.Query[models.Comment]().WhereEq("operation_id", id).OrderBy("id").Get(ctx)
}

// Queue returns the operations waiting on the key's role. The frontend also
// sees operations that became done since it last looked, so it knows which
// mocks to replace, and looking marks them as seen.
func Queue(ctx context.Context, key *models.APIKey) ([]models.Operation, error) {
	waiting := model.Query[models.Operation]().WhereIn("status", waitingStatuses(key.Role))
	if key.Role == models.Frontend {
		waiting = waiting.OrWhereGroup(doneSince(key.QueueCheckedAt))
	}

	ops, err := waiting.OrderBy("updated_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	if key.Role == models.Frontend {
		if err := model.Update(ctx, key, db.Values{"queue_checked_at": date.Now(ctx)}); err != nil {
			return nil, err
		}
	}

	return ops, nil
}

func doneSince(checkedAt *time.Time) func(*model.Builder[models.Operation]) *model.Builder[models.Operation] {
	return func(q *model.Builder[models.Operation]) *model.Builder[models.Operation] {
		q = q.WhereEq("status", models.Done)
		if checkedAt != nil {
			q = q.WhereGt("updated_at", *checkedAt)
		}

		return q
	}
}

type SearchFilters struct {
	Field  string
	Text   string
	Status models.Status
}

// Search finds operations in any status, because an operation that is still
// requested or building means someone has already asked for it.
func Search(ctx context.Context, filters SearchFilters) ([]models.Operation, error) {
	query := model.Query[models.Operation]()

	if filters.Field != "" {
		query = query.WhereJSONContains("fields", filters.Field)
	}
	if filters.Text != "" {
		pattern := "%" + filters.Text + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Operation]) *model.Builder[models.Operation] {
			return q.WhereLike("id", pattern, false).OrWhereLike("summary", pattern, false).OrWhereLike("context", pattern, false)
		})
	}
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}

	return query.OrderBy("id").Get(ctx)
}

func handOver(ctx context.Context, op *models.Operation, role models.Role, status models.Status) error {
	if op.Status == models.Done {
		return Refusal(fmt.Sprintf("%s is done, so its shape is not reopened; request a new operation for a breaking change.", op.ID))
	}
	if !models.CanHandOver(role, status) {
		return Refusal(fmt.Sprintf("The %s role cannot move an operation to %s.", role, status))
	}

	return model.Update(ctx, op, db.Values{"status": status})
}

func waitingStatuses(role models.Role) []models.Status {
	var statuses []models.Status
	for _, status := range models.Statuses {
		if models.WaitingOn(status) == role {
			statuses = append(statuses, status)
		}
	}

	return statuses
}

func jsonOrNil(value any) *db.JSON[any] {
	if value == nil {
		return nil
	}

	return new(db.NewJSON(value))
}
