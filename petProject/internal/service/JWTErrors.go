package internal


import "errors"

var (
	ErrInternal  = errors.New("Внутренняя ошибка сервера")
	ErrRegisterAlready = errors.New("Пользователь уже существует")
	ErrUserValidate = errors.New("Неверный логин или пароль")
	ErrTokenInvalid = errors.New("Невалидный токен")
	ErrTokenExpired = errors.New("Срок действия токена истек")
	ErrInvalidInfo = errors.New("Неверные учетные данные")
	ErrNotFound = errors.New("Пользователь не найден")
)
