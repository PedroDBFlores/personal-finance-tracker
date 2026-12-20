package app_errors

// InvalidCredentialsError is returned when a login attempt fails because the
// email is unknown or the password does not match.
type InvalidCredentialsError struct{}

func NewInvalidCredentialsError() error {
	return InvalidCredentialsError{}
}

func (e InvalidCredentialsError) Error() string {
	return "invalid email or password"
}
