FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY services/ ./services/
ARG SERVICE
ARG CONFIG_FILE
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/service "./services/${SERVICE}" \
    && cp "services/${SERVICE}/etc/${CONFIG_FILE}" /out/service.yaml

FROM alpine:3.23
WORKDIR /app
COPY --from=build /out/ ./
USER 65532:65532
ENTRYPOINT ["/app/service", "-f", "/app/service.yaml"]
