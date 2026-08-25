package api

import "fmt"

// confirmationResponseError records the endpoint context while adapting a
// confirmation failure into the generic API error response.
type confirmationResponseError struct {
	cause error
}

func (e confirmationResponseError) Error() string {
	return fmt.Sprintf("confirmation endpoint failed: %v", e.cause)
}

func wrapConfirmationResponseError(cause error) error {
	return confirmationResponseError{cause: cause}
}
