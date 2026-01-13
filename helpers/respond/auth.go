package respond

import "github.com/hoangviet99/vp-management-be/constant"

func MissingLogin() Respond {
	return Respond{
		Code:    constant.MISSING_USERNAME_PASSWORD,
		Message: "Username or password is missing",
		Data:    nil,
	}
}

func UsernamePasswordIncorrect() Respond {
	return Respond{
		Code:    constant.USERNAME_PASSWORD_INCORRECT,
		Message: "Username and password incorrect",
		Data:    nil,
	}
}
