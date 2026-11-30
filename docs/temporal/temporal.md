## Установка
Добавляем temporal сервис в докер или кубер.
Темпоралу нужен postgres для хранения своих объектов

## Конфигурация
Понадобится минимальная конфигурация:
```env
TEMPORAL_ADDRESS=temporal:7233
TEMPORAL_NAMESPACE=default
TEMPORAL_TASK_QUEUE=default-task-queue
```

## Worker
Основной исполнитель в виде cli-приложения, который должен
зарегистрироваться в Temporal

Примерный план:
* создаем клиента
* создаем воркера
* создаем сервис workflow
* 
