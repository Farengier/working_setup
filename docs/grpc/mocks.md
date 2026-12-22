Для мокания grpc сервисов можно использовать groxy
Пример конфига в cp.yaml

Установка
```
go install github.com/Semior001/groxy/cmd/groxy@latest
```

Запуск:
```
groxy --file.name cp.yaml --addr=:9099
```