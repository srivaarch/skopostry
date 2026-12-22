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

	client := &dns.Client{Timeout: 3 * time.Second}
	resolve := func(r *dns.Msg) (*dns.Msg, error) {
		resp, _, err := client.Exchange(r, *upstream)
		return resp, err
	}

	h := forwarder.NewHandler(bl, resolve, log.Printf)

	serv := &dns.Server{
		Addr:    *listen,
		Net:     "udp",
		Handler: h,
	}

	log.Printf("DNS forwarder is now listening on %s", *listen)
	log.Fatal(serv.ListenAndServe())

}
