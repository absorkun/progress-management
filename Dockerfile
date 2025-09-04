FROM go:1.25.1-alpine AS builder

RUN apk update --no-cache && apk upgrade --no-cache

WORKDIR /builder

COPY go.mod go.sum ./

RUN go mod download

COPY ./ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o ./bin/app -ldflags "-s -w" ./cmd/api/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o ./bin/migrate -ldflags "-s -w" ./cmd/database/migration/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o ./bin/seed -ldflags "-s -w" ./cmd/database/seed/main.go

FROM busybox

COPY --from=builder /builder/bin/app /bin/app
COPY --from=builder /builder/bin/migrate /bin/migrate
COPY --from=builder /builder/bin/seed /bin/seed

WORKDIR /prod

EXPOSE 3000

ENTRYPOINT ["./entrypoint.sh"]