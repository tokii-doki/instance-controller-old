FROM golang:1.22.1 AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 GOOS=linux go build -o /controller cmd/main.go

FROM gcr.io/distroless/base-debian11 AS relase
WORKDIR /

COPY --from=build /controller /controller
EXPOSE 9000

USER nonroot:nonroot
ENTRYPOINT ["/controller"]
