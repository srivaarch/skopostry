package main

import (
	"log"

	"github.com/miekg/dns"
)

const upstream = "1.1.1.1:53"

func handle(w dns.ResponseWriter, r *dns.Msg) {
	if len(r.Question) > 0 {
		log.Printf("Client: %s\t Name: %s\t Type: %s\n", w.RemoteAddr(), r.Question[0].Name, dns.TypeToString[r.Question[0].Qtype])
	}

	resp, _, err := new(dns.Client).Exchange(r, upstream)

	if err != nil {
		log.Printf("Upstream error: %v\n", err)
		dns.HandleFailed(w, r)
		return
	}

	w.WriteMsg(resp)
}

func main() {
	dns.HandleFunc(".", handle)
	srv := &dns.Server{Addr: "127.0.0.1:6767", Net: "udp"}
	log.Printf("Listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
