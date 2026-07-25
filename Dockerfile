# syntax=docker/dockerfile:1

# ---- Build stage ----
FROM golang:1.26 AS build
WORKDIR /src

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Build the static binary (modernc.org/sqlite is pure Go, so CGO is off)
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/srv ./cmd/srv

# ---- Runtime stage ----
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/srv /app/srv

EXPOSE 8000
ENTRYPOINT ["/app/srv"]
CMD ["-listen", ":8000"]
