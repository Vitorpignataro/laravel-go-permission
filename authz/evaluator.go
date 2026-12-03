package authz

import "context"

// Request represents an authorization request.
type Request struct {
	SubjectID string
	Action    string
	Resource  *Resource
}

// Resource represents the target of an authorization request.
type Resource struct {
	Type string
	ID   string
}

// Decision represents the result of an authorization evaluation.
// Its zero value represents denied access.
type Decision struct {
	Allowed bool
}

// Evaluator defines a generic authorization mechanism.
type Evaluator interface {
	Evaluate(
		ctx context.Context,
		request Request,
	) (Decision, error)
}
