package service

import "errors"

var (
	errInternal        = errors.New("Внутренняя ошибка сервера")
	errRegisterAlready = errors.New("Пользователь уже существует")
	errUserValidate    = errors.New("Неверный логин или пароль")
	errTokenInvalid    = errors.New("Невалидный токен")
	errTokenExpired    = errors.New("Срок действия токена истек")
)
