package customerror

type ValidationError struct {
	Message string
}

type NotFoundError struct {
	Message string
}

func (n *NotFoundError) Error() string {
	return n.Message
}

func (v *ValidationError) Error() string {
	return v.Message
}

