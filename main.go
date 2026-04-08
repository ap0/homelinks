package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"gopkg.in/yaml.v3"
)

func main() {
	addr := flag.String("addr", ":80", "listen address")
	conf := flag.String("config", "links.yaml", "path to links config")
	flag.Parse()

	links, err := loadLinks(*conf)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("loaded %d links from %s", len(links), *conf)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Path[1:] // strip leading /
		if target, ok := links[name]; ok {
			http.Redirect(w, r, target, http.StatusTemporaryRedirect)
			return
		}
		http.NotFound(w, r)
	})

	log.Printf("listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func loadLinks(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}
	links := make(map[string]string)
	if err := yaml.Unmarshal(data, &links); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}
	return links, nil
}
