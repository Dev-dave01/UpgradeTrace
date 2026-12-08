# Build stage
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/upgradetrace ./cmd/upgradetrace

# Runtime stage
FROM alpine:3.25
RUN adduser -D -u 10001 upgradetrace && apk add --no-cache ca-certificates
COPY --from=build /out/upgradetrace /usr/local/bin/upgradetrace
USER upgradetrace
WORKDIR /data
ENV DATABASE_URL=sqlite:/data/upgradetrace.db
EXPOSE 8080
ENTRYPOINT ["upgradetrace"]
CMD ["serve"]
