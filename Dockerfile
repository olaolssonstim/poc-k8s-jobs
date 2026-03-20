FROM golang:1.23-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api    ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/worker ./cmd/worker

# --- runtime ---
FROM alpine:3.20

RUN addgroup -S app && adduser -S app -G app

COPY --from=builder /out/api    /api
COPY --from=builder /out/worker /worker

USER app

# The API is the default entrypoint.
# Worker Jobs override this with command: ["/worker"].
ENTRYPOINT ["/api"]
