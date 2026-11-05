package domain

import "errors"

var (
	ErrEmptyName    = errors.New("имя не может быть пустым")
	ErrEmptyUrl     = errors.New("адрес не может быть пустым")
	ErrEmptyType    = errors.New("тип не может быть пустым")
	ErrInvalidScore = errors.New("оценка должна быть в пределах от 1 до 10 включительно")
	ErrNotFound     = errors.New("такого элемента не существует")
	ErrNameConflict = errors.New("элемент с таким именем уже существует")
	ErrDecoder      = errors.New("ошибка при переводе запроса в структуру")
)
