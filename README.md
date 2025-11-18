#Запуск приложения
 1. Убедитесь, что Docker и Docker Compose установлены на вашей системе.
 2. Запустите приложение командой:

```docker compose up```

Приложение будет доступно по адресу `http://localhost:8080`.

Или через Swagger интерфейс: `http://localhost:8080/api/swagger/index.html`


После запуска приложения вы можете отправить POST-запрос:

```curl -X 'POST' \
  'http://localhost:8080/api/v1/numbers' \
  -H 'accept: application/json' \
  -H 'Content-Type: application/json' \
  -d '{
  "value": 1
}'
```