package dberrors

import "fmt"

type NotFound struct {
	Entity string
	ID     string
}

func (err *NotFound) Error() string {
	return fmt.Sprintf("Not Found: entity=%s id=%s", err.Entity, err.ID)
}
