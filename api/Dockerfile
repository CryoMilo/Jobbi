FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/jobbi ./cmd/jobbi && \
    if [ -d ./cmd/jobbi-admin ]; then CGO_ENABLED=0 go build -o /out/jobbi-admin ./cmd/jobbi-admin; fi

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends poppler-utils ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/ /usr/local/bin/
COPY db/ /app/db/
WORKDIR /app
EXPOSE 8080
CMD ["jobbi"]
