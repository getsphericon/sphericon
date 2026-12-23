package response

// Answered is a handler's answer from a mapper that can fail.
func Answered[T any](v T, err error) (*T, error) {
	if err != nil {
		return nil, err
	}
	return &v, nil
}
