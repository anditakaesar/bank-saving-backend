package errs

import "errors"

var ErrCustomerNameExists = errors.New("customer name already exist")
var ErrCustomerNotFoundOrDeleted = errors.New("customer not found")
