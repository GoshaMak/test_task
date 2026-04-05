[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/uvnTmvcw)
# Формирование слотов
> Слоты формируются по запросу `/rooms/{roomId}/slots/list` на количество дат,\
> необходимых для кооректного ответа на запрос

# Создание ссылки на конференцию
> Ответ внешнего сервиса моделируется через генерацию случайного числа.\
> Если сервис вернул ошибку, то ссылка на конференцию не создаётся, т.е. nil\
> Ниже приведена функция имитирующая запрос к сервису
```go
func mockCreateConferenceLink() (string, error) {
	if rand.IntN(100) < 20 {
		return "", errors.New("server error")
	}
	return fmt.Sprintf("https://conferenceLink.com/%s", uuid.New().String()[:8]), nil
}
```

# Swagger
> Документация генерируется перед запуском докер контейнера (команда `make up`)\
> Документация swagger'а доступна по адресу `http://localhost:8080/swagger/index.html`

# Тесты
> Запускать тесты командой `make test`\
> Прим. E2E тесты не работают внутри контейнера
