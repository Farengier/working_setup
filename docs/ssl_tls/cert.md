# Для генерации сертификата на localhost
```bash
openssl req -x509 -newkey rsa:4096 -sha256 -days 365 \
  -nodes -keyout localhost.key -out localhost.crt \
  -subj "/CN=localhost" \
  -addext "subjectAltName=DNS:localhost,DNS:*.localhost,IP:127.0.0.1"
```

# Добавляем в корневые доверенные
```bash
sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain localhost.crt
```
