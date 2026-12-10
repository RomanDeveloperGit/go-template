# syntax=docker/dockerfile:1

FROM golang:1.27.2-alpine AS build

WORKDIR /src

# Зависимости отдельным слоем: меняются реже, чем код
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO выключен: статический бинарь без libc, работает в минимальном рантайме;
# trimpath и ldflags убирают пути сборки и отладочную информацию
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags='-s -w' \
    -o /out/app \
    ./cmd/app

FROM alpine:3.22

WORKDIR /app

COPY --from=build /out/app /app/app

# Пользователь app создаётся здесь же: в alpine его нет, без этого USER app падает на старте
RUN addgroup -S app && adduser -S -G app app

USER app

EXPOSE 8080 9090

ENTRYPOINT ["/app/app"]
