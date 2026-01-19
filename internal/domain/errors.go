package domain

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

func NewValidationError(field, message string) ValidationError {
	return ValidationError{
		Field:   field,
		Message: message,
	}
}

type NotFoundError struct {
	Resource string
	ID       interface{}
}

func (e NotFoundError) Error() string {
	return e.Resource + "не найден"
}

func NewNotFoundError(resource string, id interface{}) NotFoundError {
	return NotFoundError{
		Resource: resource,
		ID:       id,
	}
}
