# Интеграция из go для mac
```bash
sudo ln -sf ~/.colima/default/docker.sock /var/run/docker.sock
```

# Собираем image
```bash
# Авторизуемся в репозитории
docker login <registry> -u {keyid} -p {password}
docker tag {image}:{tag} <registry>/{repository_name}:{tag}
# Пуш ранее собранного образа
docker push <registry>/{repository_name}:{tag}
docker buildx build -t <имя> .

# Собрать образ
docker image build -t <login>/<app>:<tag> .
```

## Очистка
```bash
docker system prune
```

# Запускаем image

## Просто запуск с последующим удалением
```bash
docker run --rm <имя>
```

## Запуск интерактивно
```bash
docker run -it <имя>
```

## Проверка ресурсов
```bash
docker container stats
```

## Логи
```bash
docker logs <cont.name>
```

# Работаем с контейнером
```bash
docker exec -it <container> <app>
```

# Compose

## Пересоздание
Если надо пересобрать контейнер (изменилась конфигурация, обновился код, etc) - поможет пересоздание контейнера
`docker compose recreate`

## Несколько инстансов одного сервиса
Если надо несколько инстансов, то можно указать в сервисе диапазон портов
```yaml
  # var 1. use range
  ports:
    - "8080-8089:80"
  deploy:
    replicas: 4 # или можно без replicas, но запуская `docker compose up -d --scale web_app=4`

  # var 3. anchoring
  x-base-app: &base-app
    image: ...
    // etc
  services:
    app-1:
      <<: *base-app
      ports: ["8080:80"]
    app-2:
      <<: *base-app
      ports: ["8081:80"]
```

# Практика контейнеризации

## Аргументы командной строки
Если приложению нужны аргументы командной строки то запускаться оно в докерфайле должно через
```Dockerfile
ENTRYPOINT ["/appbinary"]
```
Тогда запуск передаст аргументы в appbinary
```
docker run <image> <args> 
```

## Env
Другой вариант передать параметры в приложение - env
В приложении просто читаем env-параметры а при запуске или в docker-compose их указываем
```bash
docker run -e APP_PARAM=foo <image>
```
```yaml
services:
  groxy:
    image: myapp:latest
    environment:
      APP_PARAM: foo
```
