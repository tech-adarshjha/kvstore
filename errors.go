package kvstore

type KeyAlreadyExistsError struct{}

func (*KeyAlreadyExistsError) Error() string {
	return "the key already exists in the store (use Update() instead)"
}

type KeyNotFoundError struct{}

func (*KeyNotFoundError) Error() string {
	return "the key does not exist in the store"
}

type TransactionConflictError struct{}

func (*TransactionConflictError) Error() string {
	return "the key value was updated by another goroutine (transaction conflict)"
}

type EmptyKeyError struct{}

func (*EmptyKeyError) Error() string {
	return "the key is empty"
}

type CopyInProgressError struct{}

func (*CopyInProgressError) Error() string {
	return "the copy is in progress"
}
