package utils

import "github.com/hashicorp/go-multierror"

func AppendError(err error, newErr ...error) error {
	appendedErr := multierror.Append(err, newErr...)
	if len(appendedErr.Errors) == 0 {
		return nil
	}
	return appendedErr
}
