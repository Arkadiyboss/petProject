package pkg


import "errors"

var (
	ErrUserExists   = errors.New("Пользователь уже существует")
	ErrUserNotFound = errors.New("Пользователь не найден")
	ErrInternal  = errors.New("Внутренняя ошибка")
)
