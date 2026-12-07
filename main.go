// Command metal-poster serves a local web app that generates nu metal Posters.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/web"
)

func main() {
	fake := flag.Bool("fake", false, "use the fake Gemini: canned words and placeholder images, no network calls")
	port := flag.Int("port", 7666, "port to listen on; the app listens on 127.0.0.1 only")
	postersDir := flag.String("posters", "posters", "folder where each Poster is saved")
	flag.Parse()

	if err := run(*fake, *port, *postersDir); err != nil {
		fmt.Fprintln(os.Stderr, "metal-poster:", err)
		os.Exit(1)
	}
}

func run(fake bool, port int, postersDir string) error {
	if !fake {
		return errors.New("the real Gemini client is not built yet; use `make run-fake`")
	}
	var g gemini.Client = gemini.NewFake()

	// Listen on loopback only. There is no public website (ADR-0002).
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           web.NewServer(g, postersDir),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("metal-poster: open http://%s", ln.Addr())
	return srv.Serve(ln)
}
