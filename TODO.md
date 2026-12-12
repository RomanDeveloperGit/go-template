Добавить позже:

1. В transport: grpc, websocket
2. LogStash + Kibana && Prometheus + Grafana && Jaeger + Grafana
3. Rate Limiter
4. CI/CD -> Push Docker Image
5. lefthook вызывает команды через task и не дублирует их
6. Единственный источник версий в tool-versions.yml - для локалки и для CI/CD
7. Open Telemetry
8. Тесты: unit, integration, e2e (+ mockgen, Testcontainers)
9. Усилить валидацию конфига: добавить проверки длины строк, неотрицательности значения, отсутствий превышений верхних порогов; добавить таймауты на транзакции
10. Добавить ошибки c JSON, JSON Validation Error (в поле errors перечислять все ошибки по полям)
11. Добавить DLQ + Retry Backoff + решить проблему: запрашиваем Batch N -> fetch offset сдвигается на N и следующий Poll будет с этого +N; но если вдруг ошибка где-то в предыдущей партии N и мы закоммитим ДАЖЕ только обработанные записи, то последующий fetch по-прежнему начнет с +N позиции, скипнув весь остаток необработанных; он закоммитит новый Offset, и сообщения будут утеряны
