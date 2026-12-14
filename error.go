package errorx

import (
	"fmt"
)

// errorString is an error message with a captured stack frame.
// similar to unexported [errors.errorString].
type errorString struct {
	s     string
	frame frame
}

func (e *errorString) Error() string {
	return e.s
}

func (e *errorString) Format(s fmt.State, v rune) {
	FormatError(e, s, v)
}

func (e *errorString) FormatError(p Printer) error {
	p.Print(e.s)
	e.frame.Format(p)
	return nil
}

type wrapError struct {
	err   error
	msg   string
	frame frame
}

func (e *wrapError) Error() string {
	return fmt.Sprint(e)
}

func (e *wrapError) Format(s fmt.State, v rune) {
	FormatError(e, s, v)
}

func (e *wrapError) FormatError(p Printer) error {
	p.Print(e.msg)
	e.frame.Format(p)
	return e.err
}

func (e *wrapError) Unwrap() error {
	return e.err
}
