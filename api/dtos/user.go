package dtos

type RegisterUserDto struct {
	// Email is the login email of the new user.
	Email string
	// Password is the plain-text password chosen by the user; it is hashed
	// by the usecase and never stored or logged.
	Password string
}

func NewRegisterUserDto(email, password string) RegisterUserDto {
	return RegisterUserDto{email, password}
}

type LoginUserDto struct {
	// Email is the login email of the user.
	Email string
	// Password is the plain-text password to verify.
	Password string
}

func NewLoginUserDto(email, password string) LoginUserDto {
	return LoginUserDto{email, password}
}
