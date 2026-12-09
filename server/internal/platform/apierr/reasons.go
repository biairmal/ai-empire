package apierr

import "github.com/biairmal/go-sdk/lib/errorz"

// Reason is the machine-readable meta.reason clients branch on.
type Reason string

// Every meta.reason the API returns. Validation errors (400 with meta.fields)
// and not found (404) are plain errorz codes and carry no reason.
const (
	ReasonPermissionNotHeld Reason = "PERMISSION_NOT_HELD"
	ReasonVersionConflict   Reason = "VERSION_CONFLICT"
	ReasonTooManyRows       Reason = "TOO_MANY_ROWS"
	// ReasonAccessCheckFailed: GitHub refused the project's token for a
	// repository, or the project has no token; the message says which.
	ReasonAccessCheckFailed Reason = "ACCESS_CHECK_FAILED"
	// ReasonIllegalTransition: the task is in a state that does not allow the action.
	ReasonIllegalTransition Reason = "ILLEGAL_TRANSITION"
)

// reasonCodes maps each error reason to the errorz code that selects its HTTP
// status, so a reason can never be paired with the wrong status.
var reasonCodes = map[Reason]string{
	ReasonPermissionNotHeld: errorz.CodeForbidden,
	ReasonVersionConflict:   errorz.CodeConflict,
	ReasonTooManyRows:       errorz.CodeBadRequest,
	ReasonAccessCheckFailed: errorz.CodeBadRequest,
	ReasonIllegalTransition: errorz.CodeConflict,
}
