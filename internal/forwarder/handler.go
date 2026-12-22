package forwarder

import (
	"net"

	"github.com/miekg/dns"
)

type Matcher interface{ Blocked(domain string) bool }

type Upstream func(*dns.Msg) (*dns.Msg, error)

func NewHandler(m Matcher, up Upstream, logf func(format string, args ...any)) dns.HandlerFunc {
	return func(w dns.ResponseWriter, r *dns.Msg) {
		resp := new(dns.Msg)
		resp.SetReply(r)
		resp.RecursionAvailable = true

		if len(r.Question) == 0 {
			resp.Rcode = dns.RcodeFormatError
			w.WriteMsg(resp)
			return
		}

		q := r.Question[0]
		blocked := m.Blocked(q.Name)

		if blocked {
			switch q.Qtype {
			case dns.TypeA:
				resp.Answer = append(resp.Answer, &dns.A{
					Hdr: dns.RR_Header{
						Name:   q.Name,
						Rrtype: dns.TypeA,
						Class:  dns.ClassINET,
						Ttl:    60,
					},
					A: net.IPv4zero,
				})
			case dns.TypeAAAA:
				resp.Answer = append(resp.Answer, &dns.AAAA{
					Hdr: dns.RR_Header{
						Name:   q.Name,
						Rrtype: dns.TypeAAAA,
						Class:  dns.ClassINET,
						Ttl:    60,
					},
					AAAA: net.IPv6zero,
				})
			}
		} else {
			answer, err := up(r)

			if err != nil || answer == nil {
				resp.Rcode = dns.RcodeServerFailure
				if err != nil {
					logf("Upstream error for %s: %v", q.Name, err)
				} else {
					logf("Upstream returned nil response for %s", q.Name)
				}
			} else {
				resp = answer
			}
		}

		logf("Client: %v, Name: %s, Type: %s, Blocked: %t", w.RemoteAddr(), q.Name, dns.TypeToString[q.Qtype], blocked)

		if err := w.WriteMsg(resp); err != nil {
			logf("Failed to write DNS response: %v", err)
		}

	}
}
