package errs

import "errors"

var (
	ErrCustomerNameExists        = errors.New("customer name already exist")
	ErrCustomerNotFoundOrDeleted = errors.New("customer not found")

	ErrDepositTypeParam               = errors.New("invalid page or size parameters")
	ErrDepositTypeNameExists          = errors.New("deposit type name already exist")
	ErrDepositTypeInvalidName         = errors.New("invalid deposit type name")
	ErrDepositTypeInvalidInterestRate = errors.New("annual interest rate must be > 0")
	ErrDepositTypeNotFoundOrDeleted   = errors.New("deposit type not found")

	ErrAccountNotFoundOrDeleted   = errors.New("account not found")
	ErrAccountInvalidBalance      = errors.New("balance must be > 0")
	ErrAccountNameExists          = errors.New("account name already exist")
	ErrAccountInvalidName         = errors.New("invalid account name")
	ErrAccountInsufficientBalance = errors.New("insufficient balance")
	ErrAccountBalanceNotZero      = errors.New("balance must be 0 before deleting account")
)
