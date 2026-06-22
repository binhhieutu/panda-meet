FROM golang:1.26-alpine AS build

WORKDIR /src
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download

COPY apps/api/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/panda-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/panda-api /panda-api
EXPOSE 8080
ENTRYPOINT ["/panda-api"]
