
REST API сервис для управления иерархической структурой подразделений и сотрудников компании.

- Как запустить проект

Убедитесь, что у вас установлены [Docker](https://docs.docker.com/get-docker/) и Docker Compose.

1. Клонируйте репозиторий
2. Запустите проект через Docker Compose
API Endpoints
Подразделения (Departments)

    POST /api/v1/departments — Создать новое подразделение (опционально передать parent_id).

    GET /api/v1/departments/:id?depth=1&include_employees=true — Получить информацию об отделе (поддерживает рекурсивный вывод дерева через параметр depth)

    PATCH /api/v1/departments/:id — Изменить название или родительский отдел

    DELETE /api/v1/departments/:id?mode=cascade — Удалить подразделение (поддерживает cascade для полного удаления или reassign с передачей reassign_to_department_id для переноса сотрудников)

Сотрудники (Employees)

    POST /api/v1/departments/:id/employees — Добавить нового сотрудника в конкретное подразделение
   
- Пример:
   curl -X POST http://localhost:3000/api/v1/departments \
  -H "Content-Type: application/json" \
  -d '{"name": "Головной офис"}'
  ___________________________________
  {"id":1,"name":"Головной офис","parent_id":null,"created_at":"2026-05-21T13:48:20.570320159Z"}