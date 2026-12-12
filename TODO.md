Добавить позже:
1. В transport: grpc, websocket
3. LogStash + Kibana && Prometheus + Grafana && Jaeger + Grafana
4. Rate Limiter
5. CI/CD -> Push Docker Image
6. lefthook вызывает команды через task и не дублирует их
7. Единственный источник версий в tool-versions.yml - для локалки и для CI/CD
8. Open Telemetry
9. Тесты: unit, integration, e2e (+ mockgen, Testcontainers)
10. Усилить валидацию конфига: добавить проверки длины строк, неотрицательности значения, отсутствий превышений верхних порогов; добавить таймауты на транзакции 
11. Добавить ошибки c JSON, JSON Validation Error (в поле errors перечислять все ошибки по полям)
12. CI/CD Release починить
