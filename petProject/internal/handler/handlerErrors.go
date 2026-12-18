package handler

import "errors"

var (
	errInvalidMethod  = errors.New("Неверный метод запроса")
	errInvalidRequest = errors.New("Неккоретный запрос")
	errLoginEmpty     = errors.New("Логин не заполнен")
	errPasswordEmpty  = errors.New("Пароль не заполнен")
	errTokenEmpty     = errors.New("Не передан токен")
	errInternal       = errors.New("Внутренняя ошибка сервиса")
	errTokenInvalid   = errors.New("Неверный формат токена")
)
