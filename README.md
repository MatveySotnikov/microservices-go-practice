# Microservices Go Practice (PZ #1)
Учебный проект по разделению монолитного приложения на микросервисы. Включает в себя два независимых сервиса, взаимодействующих по протоколу HTTP. Выполнил Сотников М.Е. ЭФМО-01-25

---

Система состоит из двух компонентов:
1.  **User Service** (`:8081`): Хранилище данных о пользователях.
2.  **Order Service** (`:8082`): Управление заказами. Умеет запрашивать данные о владельце заказа у User Service для формирования полного отчета.

---

## Запуск User Service
```bash
cd user-service
go run cmd/server/main.go
```

## Запуск Order Service

```bash
cd order-service

# Установка переменной окружения (для Linux/macOS)
USER_SERVICE_URL=http://localhost:8081
go run cmd/server/main.go

# Или для PowerShell (Windows)
$env:USER_SERVICE_URL="http://localhost:8081"
go run cmd/server/main.go
```
---

## Эндпоинты
User Service
GET /users/{id} — получение базовой информации о пользователе.

<img width="841" height="512" alt="GetUsers" src="https://github.com/user-attachments/assets/141de4df-9acd-4bb7-adff-f86155b4992b" />

Обращение к несуществуещему пользователю возвращает ошибку 404

<img width="828" height="208" alt="GetUser404" src="https://github.com/user-attachments/assets/f4df2096-1fd2-4e7d-80b1-e45f49fe61e7" />

---

Order Service
GET /orders/{id} — получение данных о заказе (только ID пользователя).

<img width="989" height="525" alt="OrdersIDOnly" src="https://github.com/user-attachments/assets/900e5e25-7580-4204-87b6-43dc857bc981" />


GET /orders/{id}/full — агрегированный запрос. Возвращает данные заказа вместе с деталями пользователя из User Service.

<img width="1019" height="530" alt="OrdersFull" src="https://github.com/user-attachments/assets/e3f06997-1dc9-42e6-a664-2feecc2c87f8" />

Обращение к /full при выключенном user-service также вызывает ошибку

<img width="1060" height="249" alt="ErrorService" src="https://github.com/user-attachments/assets/b7761019-4566-4d82-97d4-40769f1c4ff6" />



---

* Реализовано общее логирование запросов в пакете internal/middleware. Выводит метод, путь и время выполнения запроса.

  
<img width="733" height="101" alt="logger" src="https://github.com/user-attachments/assets/3986dbb9-6b86-4e21-b1ff-adaaf252a0f5" />

  
* Адрес внешнего сервиса (USER_SERVICE_URL) и порт (PORT) настраиваются через переменные окружения.

<img width="982" height="130" alt="Env" src="https://github.com/user-attachments/assets/3cced010-9926-4d89-8be0-eb671d6d8f7e" />

* Настроен таймаут (3 секунды) для предотвращения бесконечного ожидания ответа от зависимого сервиса.

