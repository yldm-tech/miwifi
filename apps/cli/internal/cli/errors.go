package cli

import (
	"context"
	"errors"
	"net"

	"github.com/yldm-tech/miwifi/packages/miwifi"
)

// Exit codes are part of the CLI contract so scripts and agents can branch on the kind of failure without parsing messages.
const (
	ExitOK                   = 0
	ExitError                = 1
	ExitUsage                = 2
	ExitConfirmationRequired = 3
	ExitAuth                 = 4
	ExitUnreachable          = 5
	ExitOutcomeUnknown       = 6
)

// Error codes reported in the JSON error envelope; each maps to one exit code.
const (
	CodeError                = "error"
	CodeUsage                = "usage"
	CodeConfirmationRequired = "confirmation_required"
	CodeAuthRequired         = "auth_required"
	CodeAuthFailed           = "auth_failed"
	CodeUnreachable          = "router_unreachable"
	CodeOutcomeUnknown       = "outcome_unknown"
)

// CLIError is a failure with a stable code, an exit status and an optional hint naming the flag or step that resolves it.
type CLIError struct {
	Code string
	Exit int
	Msg  string
	Hint string
	Err  error
}

func (e *CLIError) Error() string {
	if e.Msg != "" {
		return e.Msg
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Code
}

func (e *CLIError) Unwrap() error { return e.Err }

func usageError(msg string) error {
	return &CLIError{Code: CodeUsage, Exit: ExitUsage, Msg: msg}
}

func confirmationRequired(prompt string) error {
	return &CLIError{
		Code: CodeConfirmationRequired,
		Exit: ExitConfirmationRequired,
		Msg:  "confirmation required but no input was available: " + prompt,
		Hint: "pass --yes to confirm, or --dry-run to preview",
	}
}

func authRequired(msg, hint string) error {
	return &CLIError{Code: CodeAuthRequired, Exit: ExitAuth, Msg: msg, Hint: hint}
}

// classify turns any error from a command into a CLIError so the caller can report a code and exit status.
func classify(err error) *CLIError {
	var ce *CLIError
	if errors.As(err, &ce) {
		return ce
	}
	var apiErr *miwifi.APIError
	if errors.As(err, &apiErr) && apiErr.Path == "xqsystem/login" {
		return &CLIError{Code: CodeAuthFailed, Exit: ExitAuth, Err: err, Hint: "check the admin password; run 'miwifi login' to save it"}
	}
	if errors.Is(err, miwifi.ErrAuthRequired) {
		return &CLIError{Code: CodeAuthRequired, Exit: ExitAuth, Err: err, Hint: "run 'miwifi login' or set MIWIFI_PASSWORD"}
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return &CLIError{Code: CodeUnreachable, Exit: ExitUnreachable, Err: err, Hint: "the router did not answer in time; retrying is safe for read commands"}
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return &CLIError{Code: CodeUnreachable, Exit: ExitUnreachable, Err: err, Hint: "check that the router address is reachable"}
	}
	return &CLIError{Code: CodeError, Exit: ExitError, Err: err}
}
