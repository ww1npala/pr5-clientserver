# Практична робота № 5

## REST-сервіс на Gin та PostgreSQL

**Виконав:** Тарновський Артур  
**Група:** КН-41

### 1. Мета роботи

Ознайомитися з розробкою REST API на базі фреймворку Gin, навчитися працювати з PostgreSQL через GORM, реалізувати CRUD-операції, декларативну валідацію вхідних даних через `binding`, криптографічне хешування паролів за допомогою `bcrypt` та автентифікацію користувачів за допомогою JWT.

### 2. Використані технології

- Go 1.22+
- Gin Framework (`github.com/gin-gonic/gin`)
- PostgreSQL
- GORM (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- `golang.org/x/crypto/bcrypt`
- JWT (`github.com/golang-jwt/jwt/v5`)

### 3. Структура проєкту

```text
pr5-go-gin-incident-tracker/
├── internal/
│   ├── database/
│   │   └── database.go
│   ├── dto/
│   │   ├── auth_dto.go
│   │   └── incident_dto.go
│   ├── handler/
│   │   ├── auth_handler.go
│   │   └── incident_handler.go
│   └── model/
│       ├── incident.go
│       └── user.go
├── go.mod
├── go.sum
├── main.go
└── README.md
```

### 4. Реалізований функціонал

**Рівень 1 — REST API та база даних**

- Створено HTTP-сервер на Gin.
- Налаштовано підключення до PostgreSQL через GORM.
- Реалізовано моделі `Incident` та `User`.
- Налаштовано автоматичне створення таблиць через `AutoMigrate`.
- Створено DTO з правилами валідації (`binding`).
- Реалізовано створення та отримання інцидентів.

**Рівень 2 — Розширений функціонал**

- Реалізовано повний CRUD для інцидентів.
- Додано отримання інциденту за ID.
- Реалізовано зміну статусу через `PATCH`.
- Реалізовано видалення інцидентів (`204 No Content`).
- Додано реєстрацію користувачів.
- Паролі зберігаються у вигляді `bcrypt`-хешів.
- Реалізовано авторизацію з видачею JWT-токена терміном дії 24 години.

### 5. API-маршрути

| Метод | Маршрут | Призначення |
|---|---|---|
| POST | `/api/v1/incidents` | Створення інциденту |
| GET | `/api/v1/incidents` | Отримання всіх інцидентів |
| GET | `/api/v1/incidents/:id` | Отримання інциденту за ID |
| PATCH | `/api/v1/incidents/:id/status` | Зміна статусу |
| DELETE | `/api/v1/incidents/:id` | Видалення інциденту |
| POST | `/api/v1/auth/register` | Реєстрація |
| POST | `/api/v1/auth/login` | Авторизація |

### 6. Запуск проєкту

Необхідно мати встановлені Go 1.22+ та Docker.

Запуск контейнера PostgreSQL:

```powershell
docker run -d --name postgres-dev -e POSTGRES_PASSWORD=postgres -p 5432:5432 postgres:alpine
```

Завантаження залежностей:

```powershell
go mod tidy
```

Запуск сервера:

```powershell
go run .
```

Сервер працює за адресою: `http://localhost:8080`

### 7. Результати виконання та скриншоти

У ході тестування перевірено роботу REST API, взаємодію з PostgreSQL, валідацію даних, реєстрацію та авторизацію користувачів.

**1. Запуск сервера**

Підключення до PostgreSQL, автоматична міграція моделей та успішний запуск Gin.

<img width="958" height="360" alt="image" src="https://github.com/user-attachments/assets/a5c3c6f5-464b-40b6-98dc-ba2f17dbf05c" />


**2. Реєстрація користувача**

Перевірено створення нового користувача та збереження його даних у базі.

<img width="681" height="158" alt="image" src="https://github.com/user-attachments/assets/cf1e3515-a5e2-4480-8b2b-e863c1e4319e" />


**3. Авторизація та JWT**

Перевірено вхід користувача та отримання JWT-токена.

<img width="957" height="175" alt="image" src="https://github.com/user-attachments/assets/c9f71aff-4d1c-4b76-b7ed-0d1af95907b5" />


**4. Створення інциденту**

Перевірено POST-запит та створення нового інциденту з пріоритетом `critical`.

<img width="1179" height="169" alt="image" src="https://github.com/user-attachments/assets/237f8e71-798b-43d8-ab36-53671e50c8d5" />


**5. Валідація даних**

Перевірено відхилення некоректного значення пріоритету `urgent` з відповіддю `400 Bad Request`.

<img width="1177" height="161" alt="image" src="https://github.com/user-attachments/assets/38b2497a-58ac-46e9-8eb0-d28e715edd19" />


**6. Отримання інцидентів**

Перевірено отримання списку інцидентів та окремого запису за ID.

<img width="1178" height="292" alt="image" src="https://github.com/user-attachments/assets/f0c2f9fa-4237-4ef1-81a6-7130658b8341" />


**7. Зміна статусу**

Перевірено оновлення статусу інциденту через `PATCH`.

<img width="1176" height="182" alt="image" src="https://github.com/user-attachments/assets/d9479121-12c2-47d6-8f94-53b115d699c2" />


**8. Видалення інциденту**

Перевірено видалення запису з відповіддю `204 No Content` та отримання порожнього списку.

<img width="747" height="173" alt="image" src="https://github.com/user-attachments/assets/e471a8aa-d99e-412c-bd34-dedd64da14a7" />


**9. Обробка помилок**

Перевірено відповіді `404 Not Found` для неіснуючого інциденту та `401 Unauthorized` для неправильного пароля.

<img width="1181" height="259" alt="image" src="https://github.com/user-attachments/assets/cdf73650-9de3-471f-9959-36f572893b51" />


### 8. Висновок

Під час виконання практичної роботи було розроблено REST-сервіс обліку інцидентів на мові Go з використанням фреймворку Gin та СУБД PostgreSQL через GORM. Реалізовано повний цикл CRUD-операцій, валідацію вхідних DTO, хешування паролів за допомогою `bcrypt` та автентифікацію користувачів із видачею JWT-токенів.
