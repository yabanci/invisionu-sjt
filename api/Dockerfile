FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o api .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/api .
COPY --from=builder /app/internal/db/migrations ./internal/db/migrations
COPY --from=builder /app/questions_seed.json .
COPY --from=builder /app/essay_questions_seed.json .
EXPOSE 8080
CMD ["./api"]
