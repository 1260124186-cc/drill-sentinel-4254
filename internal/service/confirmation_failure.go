package service

import "fmt"

// confirmationFailure adds operation context before it leaves the service
// layer. The wrapped cause is retained only as text in this implementation.
type confirmationFailure struct {
	cause error
}

func (e confirmationFailure) Error() string {
	return fmt.Sprintf("checkpoint confirmation rejected: %v", e.cause)
}

func wrapConfirmationFailure(cause error) error {
	return confirmationFailure{cause: cause}
}
