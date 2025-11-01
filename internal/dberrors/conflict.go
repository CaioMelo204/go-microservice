package dberrors

type ConflictError struct{}

func (e *ConflictError) Error() string {
	return "Conflict Error"
}
