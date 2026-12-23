# Build from the repository root:
#   docker build -t cafe-flow-wait waitapi

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod *.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /waitapi .

# distroless rather than scratch: the upstream is https, so it needs CA roots
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /waitapi /waitapi
ENV WAIT_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/waitapi"]
