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
	Key             string
	Summary         string
	Context         string
	Method          *string
	Path            *string
	RequestSchema   any
	ResponseSchema  any
	ExampleResponse any
}

// FindOperation looks an operation up by its resource.action key inside one
// project, so two projects may each have their own orders.show.
func FindOperation(ctx context.Context, projectID int64, key string) (models.Operation, error) {
	return inProject(projectID).WhereEq("key", key).First(ctx)
}

// RequestOperation files a new operation in requested. When the key already
// exists in the project it returns the existing operation and false, so a
// second screen that needs the same thing joins the first request instead of
// duplicating it.
func RequestOperation(ctx context.Context, projectID int64, req OperationRequest) (models.Operation, bool, error) {
	op := models.Operation{
		ProjectID:       projectID,
		Key:             req.Key,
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
		existing, err := FindOperation(ctx, projectID, req.Key)

		return existing, false, err
	}
	if err != nil {
		return models.Operation{}, false, fmt.Errorf("create operation %s: %w", req.Key, err)
	}

	return op, true, nil
}

// CommentOn adds to an operation's thread and, when status is given, hands
// the turn to the role that status waits on.
func CommentOn(ctx context.Context, projectID int64, role models.Role, key, body string, status *models.Status) (models.Comment, error) {
	var comment models.Comment

	err := db.Transaction(ctx, func(ctx context.Context) error {
		op, err := inProject(projectID).WhereEq("key", key).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		if status != nil {
			if err := handOver(ctx, &op, role, *status); err != nil {
				return err
			}
		}

		comment = models.Comment{OperationID: op.ID, AuthorRole: role, Kind: models.PlainComment, Body: body, Status: status}

		return model.Create(ctx, &comment)
	})

	return comment, err
}

// Accept agrees the proposed shape, which commits the backend to building it.
func Accept(ctx context.Context, projectID int64, key string) (models.Operation, error) {
	return advance(ctx, projectID, key, models.Requested, models.Agreed, "Accepted the proposed shape.")
}

// MarkDone records that the backend has built an agreed operation, which puts
// it in the frontend's queue so the mock gets replaced.
func MarkDone(ctx context.Context, projectID int64, key string) (models.Operation, error) {
	return advance(ctx, projectID, key, models.Agreed, models.Done, "Built it. The real endpoint is ready to call.")
}

// advance moves an operation one step along the backend's side of the workflow
// and records the step in its thread.
func advance(ctx context.Context, projectID int64, key string, from, to models.Status, body string) (models.Operation, error) {
	var op models.Operation

	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if op, err = inProject(projectID).WhereEq("key", key).LockForUpdate().First(ctx); err != nil {
			return err
		}

		if op.Status != from {
			return Refusal(fmt.Sprintf("%s is %s; only an operation that is %s can become %s.", op.Key, op.Status, from, to))
		}

		if err := model.Update(ctx, &op, db.Values{"status": to}); err != nil {
			return err
		}

		step := models.Comment{OperationID: op.ID, AuthorRole: models.Backend, Kind: models.PlainComment, Body: body, Status: &to}

		return model.Create(ctx, &step)
	})

	return op, err
}

// Thread returns an operation's comments, oldest first.
func Thread(ctx context.Context, op *models.Operation) ([]models.Comment, error) {
	return model.Query[models.Comment]().WhereEq("operation_id", op.ID).OrderBy("id").Get(ctx)
}

// Queue returns the operations in the key's project that wait on its role.
// The frontend also sees operations that became done since it last looked, so
// it knows which mocks to replace, and looking marks them as seen.
func Queue(ctx context.Context, key *models.APIKey) ([]models.Operation, error) {
	waiting := inProject(key.ProjectID).WhereGroup(func(q *model.Builder[models.Operation]) *model.Builder[models.Operation] {
		q = q.WhereIn("status", waitingStatuses(key.Role))
		if key.Role == models.Frontend {
			q = q.OrWhereGroup(doneSince(key.QueueCheckedAt))
		}

		return q
	})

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

type SearchFilters struct {
	Field  string
	Text   string
	Status models.Status
}

// Search finds a project's operations in any status, because an operation
// that is still requested or building means someone has already asked for it.
func Search(ctx context.Context, projectID int64, filters SearchFilters) ([]models.Operation, error) {
	query := inProject(projectID)

	if filters.Field != "" {
		query = query.WhereJSONContains("fields", filters.Field)
	}
	if filters.Text != "" {
		pattern := "%" + filters.Text + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Operation]) *model.Builder[models.Operation] {
			return q.WhereLike("key", pattern, false).OrWhereLike("summary", pattern, false).OrWhereLike("context", pattern, false)
		})
	}
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}

	return query.OrderBy("key").Get(ctx)
}

func inProject(projectID int64) *model.Builder[models.Operation] {
	return model.Query[models.Operation]().WhereEq("project_id", projectID)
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

func handOver(ctx context.Context, op *models.Operation, role models.Role, status models.Status) error {
	if op.Status == models.Done {
		return Refusal(fmt.Sprintf("%s is done, so its shape is not reopened; request a new operation for a breaking change.", op.Key))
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
