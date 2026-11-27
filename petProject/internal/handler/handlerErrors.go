package handler


import "errors"

var (
	ErrInvalidMethod  = errors.New("Неверный метод запроса")
	ErrInvalidRequest = errors.New("Неккоретный запрос")
	ErrLoginEmpty = errors.New("Логин не заполнен")
	ErrPasswordEmpty = errors.New("Пароль не заполнен")
	ErrTokenEmpty = errors.New("Не передан токен")
)