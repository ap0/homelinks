FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum main.go ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /homelinks .

FROM scratch
COPY --from=build /homelinks /homelinks
ENTRYPOINT ["/homelinks", "-config", "/config/links.yaml"]
