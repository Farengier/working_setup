Для мокания grpc сервисов можно использовать groxy
Пример конфига в cp.yaml

Установка
```
go install github.com/Semior001/groxy/cmd/groxy@latest
# Или докер
docker pull semior/groxy:latest
```

Запуск:
```
groxy --file.name cp.yaml --addr=:9099
# Или докер
docker run --rm -p 8080:8080 \
  -v "$(pwd)/groxy.yml:/etc/groxy/groxy.yml:ro" \
  semior/groxy:latest --file.name=/etc/groxy/groxy.yml
```