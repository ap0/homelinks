# homelinks

A tiny go/ link redirect server for your home network.

Navigate to `go/plex` and get redirected to your Plex server. Add as many links as you want via a simple YAML config.

## Config

Copy the example and add your links:

```bash
cp links.example.yaml links.yaml
```

```yaml
plex: http://192.168.1.100:32400/
unraid: http://192.168.1.50/
```

## Run with Docker

```bash
docker run -d \
  -v /path/to/links.yaml:/config/links.yaml \
  -p 80:80 \
  ghcr.io/ap0/homelinks
```

## DNS setup

For `go/plex` to work in your browser, you need `go` to resolve to the machine running homelinks. Add a DNS entry on your router or local DNS server (Pi-hole, AdGuard Home, etc.) pointing `go` to the host IP.

## Build from source

```bash
go build -o homelinks .
./homelinks -config links.yaml
```

Flags:

- `-config` — path to links YAML file (default: `links.yaml`)
- `-addr` — listen address (default: `:80`)
