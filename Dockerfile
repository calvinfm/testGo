FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o api ./main.go

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build /app/api .
EXPOSE 8080
ENTRYPOINT ["./api"]

