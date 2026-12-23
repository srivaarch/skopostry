package main

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/miekg/dns"
	"github.com/srivaarch/skopostry/internal/blocklist"
	"github.com/srivaarch/skopostry/internal/forwarder"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:6767", "Listening address")
	upstream := flag.String("upstream", "1.1.1.1:53", "upstream resolver")
	listPath := flag.String("blocklist", "", "Optional path to blocklist file")
	flag.Parse()

	bl := blocklist.New()
	if *listPath != "" {
		f, err := os.Open(*listPath)
		if err != nil {
			log.Fatal(err)
		}

		defer f.Close()

		bl, err = blocklist.Parse(f)
		if err != nil {
			log.Fatal(err)
		}

		log.Printf("Loaded the provided blocklist from %s", *listPath)

	}

	resolve := forwarder.NewResolver(*upstream, 3*time.Second)
	h := forwarder.NewHandler(bl, resolve, log.Printf)

	errc := make(chan error, 2)

	for _, network := range []string{"tcp", "udp"} {
		srv := &dns.Server{
			Addr:    *listen,
			Net:     network,
			Handler: h,
		}

		go func(s *dns.Server) {
			log.Printf("DNS forwarder listening on %s (%s)", s.Addr, s.Net)
			errc <- s.ListenAndServe()
		}(srv)
	}

	log.Fatal(<-errc)

}
