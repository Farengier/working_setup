# Лимиты кластера
kubectl get nodes -o custom-columns='NAME:.metadata.name,CPU:.status.allocatable.cpu,MEM:.status.allocatable.memory'
kubectl describe node | sed -n '/Allocated resources/,/Events/p'

# Проверка чарта
helm lint .local/deploy

# Генерация чарта в yaml
helm template <name> .local/deploy -f .local/deploy/values.local.yaml > .local/test.yaml
helm template <name> .local/deploy -f .local/deploy/values.local.yaml | grep "something" -C 10

# Запуск/раскатка
helm install <name> .local/deploy -n <namespace> -f .local/deploy/values.local.yaml
helm upgrade --install <name> .local/deploy -n <namespace> --create-namespace -f .local/deploy/values.local.yaml

watch 'kubectl -n <namespace> get pods'

# Удаление
helm uninstall <name> -n <namespace>
