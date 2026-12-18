package storage

import "errors"

var (
	errUserExists   = errors.New("Пользователь уже существует")
	errUserNotFound = errors.New("Пользователь не найден")
	errInternal     = errors.New("Внутренняя ошибка")
)
