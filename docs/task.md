Task - такая себе заменя Make

Taskfile.yaml
```yaml
version: '3'
silent: false

# Переменные
vars:
  LOCAL_BIN: "{{.USER_WORKING_DIR}}/bin"

# Окружение
dotenv: ['.env']
env:
  ALLURE_RESULTS_DIR: "{{.USER_WORKING_DIR}}/.allure/results"

tasks:
  default:
    silent: true
    cmds:
      - echo Project {{.SERVICE_NAME}}
      - task -l

  _local-bin:
    silent: true
    cmds:
      - if [ ! -f "{{.LOCAL_BIN}}/gcov2lcov"               ]; then GOBIN={{.LOCAL_BIN}} go install -mod=mod github.com/jandelgado/gcov2lcov@latest                           ; fi
      - if [ ! -f "{{.LOCAL_BIN}}/mockery"                 ]; then GOBIN={{.LOCAL_BIN}} go install -mod=mod github.com/vektra/mockery/v3@v3.9.2                              ; fi

  _generate-mocks:
    silent: true
    deps:
      - _local-bin
    cmds:
      - rm -rf {{.USER_WORKING_DIR}}/test/mocks
      - "{{.LOCAL_BIN}}/mockery --config mockery.yml"

  test:
    silent: true
    desc: Запускает тесты
    deps:
      - _local-bin
      - _generate-mocks
    cmds:
      - echo "=== Запускаем тесты ==="
      - go test {{.USER_WORKING_DIR}}/... -count=1 -coverprofile=./coverage.out || true # Не завершаем task проваленными тестами
      - "{{.LOCAL_BIN}}/gcov2lcov -infile=coverage.out -outfile=lcov.info"

  test-report:
    silent: true
    desc: Запусает тесты с открытием allure отчета
    deps:
      - test
    cmds:
      - echo "=== Генерируем отчеты ==="
      - allure generate {{.USER_WORKING_DIR}}/.allure/results -o {{.USER_WORKING_DIR}}/.allure/report --clean
      - allure open {{.USER_WORKING_DIR}}/.allure/report
  
  test-clear:
    silent: true
    desc: Очищает результаты запуска тестов
    cmds: 
      - echo "=== Чистим отчеты ==="
      - rm -rf {{.USER_WORKING_DIR}}/.allure/results
      - rm -rf {{.USER_WORKING_DIR}}/.allure/report
```