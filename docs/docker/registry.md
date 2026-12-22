# Свое хранилище образов

## Самый простой способ - файлами
```
docker save myapp:1.0
docker load
```

## Менее простой способ - использовать registry

```bash
docker run -d \
  -p 5000:5000 \
  --restart always \
  --name registry \
  -v "$PWD/registry-data:/var/lib/registry" \
  registry:3
```

Не забываем указать volume для хранения образов `-v "$PWD/registry-data:/var/lib/registry"`
На localhost без сертификатов

```bash
docker image build -t localhost:5000/myapp:1.0 .
docker push localhost:5000/myapp:1.0
docker pull localhost:5000/myapp:1.0
```

Если доступен по сети:
* не забыть пароли
* не забыть fail2ban
* прочие секурити-огнестены

### Доступ по JWT
Пишем параметры JWT провайдера
```yaml
environment:
  REGISTRY_AUTH: token
  REGISTRY_AUTH_TOKEN_REALM: https://example.com
  REGISTRY_AUTH_TOKEN_SERVICE: https://example.com
  REGISTRY_AUTH_TOKEN_ISSUER: https://example.com
  REGISTRY_AUTH_TOKEN_ROOTCERTBUNDLE: /auth/token-cert.pem
volumes:
  - ./auth:/auth:ro
```

Делаем ключ и сертификат
```bash
mkdir -p auth
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 \
  -keyout auth/token-key.pem \
  -out auth/token-cert.pem \
  -days 365 -nodes -subj "/CN=registry-auth"
```

Пример сервиса авторизации в jwt.go

Значения REGISTRY_AUTH_TOKEN_REALM и REGISTRY_AUTH_TOKEN_ISSUER должны один в один совпадать с константой issuer в коде, а REGISTRY_AUTH_TOKEN_SERVICE — с тем значением service, которое клиент передает в query-параметре.

Формат kid. Функция libtrustKID берет первые 30 байт (240 бит) от SHA-256 публичного ключа в DER, кодирует их в Base32 без padding и делит двоеточиями на 12 групп по 4 символа — именно такой формат ждет проверка по ROOTCERTBUNDLE. (Если в registry:3 настроить jwks.json вместо ROOTCERTBUNDLE, в kid можно подставлять любую строку.)