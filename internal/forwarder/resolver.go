package forwarder

import (
	"errors"
	"time"

	"github.com/miekg/dns"
)

func NewResolver(addr string, timeout time.Duration) Upstream {
	udp := &dns.Client{Net: "udp", Timeout: timeout}
	tcp := &dns.Client{Net: "tcp", Timeout: timeout}

	return func(r *dns.Msg) (*dns.Msg, error) {

		resp, _, err := udp.Exchange(r, addr)
		if err != nil {
			return nil, err
		}
		if resp == nil {
			return nil, errors.New("upstream returned nil UDP response")
		}
		if resp.Truncated {
			resp, _, err = tcp.Exchange(r, addr)
			if err != nil {
				return nil, err
			}
			if resp == nil {
				return nil, errors.New("upstream return nil TCP response")
			}
		}
		return resp, nil
	}
}
