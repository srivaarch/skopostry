package forwarder

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/miekg/dns"
	"github.com/srivaarch/skopostry/internal/blocklist"
)

type fakeMatcher map[string]bool

func (f fakeMatcher) Blocked(domain string) bool {
	return f[domain]
}

type fakeUpstream struct {
	calls int
	resp  *dns.Msg
	err   error
}

func (f *fakeUpstream) Resolve(r *dns.Msg) (*dns.Msg, error) {
	f.calls++
	return f.resp, f.err
}

func makeQuery(name string, qtype uint16) *dns.Msg {
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(name), qtype)
	return msg
}

func noLog(string, ...any) {}

type fakeWriter struct {
	dns.ResponseWriter
	got *dns.Msg
}

func (f *fakeWriter) WriteMsg(m *dns.Msg) error {
	f.got = m
	return nil
}

func (f *fakeWriter) RemoteAddr() net.Addr {
	return &net.UDPAddr{
		IP:   net.ParseIP("10.10.10.78"),
		Port: 5000,
	}
}

func TestBlockedA(t *testing.T) {
	up := &fakeUpstream{}
	h := NewHandler(fakeMatcher{"ads.example.com.": true}, up.Resolve, noLog)
	w := &fakeWriter{}

	h(w, makeQuery("ads.example.com.", dns.TypeA))

	if w.got == nil {
		t.Fatal("No response was written")
	}
	if w.got.Rcode != dns.RcodeSuccess {
		t.Errorf("rcode = %d, wanted NOERROR instead", w.got.Rcode)
	}
	if len(w.got.Answer) != 1 {
		t.Fatalf("Received %d answers, expected 1", len(w.got.Answer))
	}

	a, ok := w.got.Answer[0].(*dns.A)

	if !ok {
		t.Fatalf("Answer is %T, expected *dns.A", w.got.Answer[0])
	}
	if !a.A.Equal(net.IPv4zero) {
		t.Errorf("Answer = %v, expected 0.0.0.0", a.A)
	}
	if up.calls != 0 {
		t.Errorf("Upstream called %d times for a blocked name", up.calls)
	}
}

func TestBlockedAAAA(t *testing.T) {
	up := &fakeUpstream{}
	h := NewHandler(fakeMatcher{"ads.example.com.": true}, up.Resolve, noLog)
	w := &fakeWriter{}

	h(w, makeQuery("ads.example.com.", dns.TypeAAAA))

	if w.got == nil {
		t.Fatal("No response was written")
	}
	if w.got.Rcode != dns.RcodeSuccess {
		t.Errorf("rcode = %d, wanted NOERROR instead", w.got.Rcode)
	}
	if len(w.got.Answer) != 1 {
		t.Fatalf("Received %d answers, expected 1", len(w.got.Answer))
	}

	a, ok := w.got.Answer[0].(*dns.AAAA)

	if !ok {
		t.Fatalf("Answer is %T, expected *dns.AAAA", w.got.Answer[0])
	}
	if !a.AAAA.Equal(net.IPv6zero) {
		t.Errorf("Answer = %v, expected ::", a.AAAA)
	}
	if up.calls != 0 {
		t.Errorf("Upstream called %d times for a blocked name", up.calls)
	}
}

func TestFormErrorNoQuestion(t *testing.T) {
	h := NewHandler(fakeMatcher{}, (&fakeUpstream{}).Resolve, noLog)
	w := &fakeWriter{}

	h(w, new(dns.Msg))

	if w.got == nil || w.got.Rcode != dns.RcodeFormatError {
		t.Errorf("Expected FORMERR, recieved %+v", w.got)
	}
}

func TestBlockedOtherTypeEmpty(t *testing.T) {
	up := &fakeUpstream{}
	h := NewHandler(fakeMatcher{"ads.example.com.": true}, up.Resolve, noLog)
	w := &fakeWriter{}

	h(w, makeQuery("ads.example.com.", dns.TypeMX))

	if w.got == nil {
		t.Fatal("No response was written")
	}

	if w.got.Rcode != dns.RcodeSuccess {
		t.Errorf("rcode = %d, expected NOERROR", w.got.Rcode)
	}

	if len(w.got.Answer) != 0 {
		t.Errorf("Received %d answers, expected 0", len(w.got.Answer))
	}

	if up.calls != 0 {
		t.Errorf("Upstream called %d times, expected 0", up.calls)
	}
}

func TestAllowedPasses(t *testing.T) {
	answer := new(dns.Msg)
	answer.SetReply(makeQuery("google.com", dns.TypeA))
	answer.Answer = append(answer.Answer, &dns.A{
		Hdr: dns.RR_Header{
			Name:   "google.com",
			Rrtype: dns.TypeA,
			Class:  dns.ClassINET,
			Ttl:    60,
		},
		A: net.ParseIP("1.2.3.4").To4(),
	})

	up := &fakeUpstream{resp: answer}
	h := NewHandler(fakeMatcher{}, up.Resolve, noLog)
	w := &fakeWriter{}

	h(w, makeQuery("google.com", dns.TypeA))

	if w.got == nil {
		t.Fatal("No response was written")
	}

	if up.calls != 1 {
		t.Errorf("Upstream called %d times, expected 1", up.calls)
	}

	a, ok := w.got.Answer[0].(*dns.A)

	if !ok {
		t.Fatalf("Answer is %T, expected *dns.A", w.got.Answer[0])
	}

	if len(w.got.Answer) != 1 {
		t.Fatalf("Got %d answers, expected 1", len(w.got.Answer))
	}

	if !a.A.Equal(net.ParseIP("1.2.3.4")) {
		t.Errorf("Answer = %v, expected 1.2.3.4", a.A)
	}
}

func TestUpstreamErrorReturnsServFail(t *testing.T) {
	up := &fakeUpstream{err: errors.New("timeout")}
	h := NewHandler(fakeMatcher{}, up.Resolve, noLog)
	w := &fakeWriter{}

	h(w, makeQuery("google.com", dns.TypeA))

	if w.got == nil {
		t.Fatal("No response was written")
	}

	if w.got.Rcode != dns.RcodeServerFailure {
		t.Errorf("rcode = %d, expected SERVFAIL", w.got.Rcode)
	}
}

func TestUpstreamNilResponseReturnsServFail(t *testing.T) {
	up := &fakeUpstream{}
	h := NewHandler(fakeMatcher{}, up.Resolve, noLog)
	w := &fakeWriter{}

	h(w, makeQuery("google.com", dns.TypeA))

	if w.got == nil {
		t.Fatal("No response was written")
	}

	if w.got.Rcode != dns.RcodeServerFailure {
		t.Errorf("rcode = %d, expected SERVFAIL", w.got.Rcode)
	}
}

func TestBlockedSubdomainsWithBlocklistTrie(t *testing.T) {
	bl := blocklist.New()
	bl.Add("example.com")

	up := &fakeUpstream{}
	h := NewHandler(bl, up.Resolve, noLog)

	domains := []string{"ads.example.com", "x.example.com"}

	for _, domain := range domains {
		t.Run(domain, func(t *testing.T) {
			w := &fakeWriter{}
			h(w, makeQuery(domain, dns.TypeA))

			if w.got == nil {
				t.Fatal("No response was written")
			}
			if w.got.Rcode != dns.RcodeSuccess {
				t.Errorf("rcode = %d, expected NOERROR", w.got.Rcode)
			}
			if len(w.got.Answer) != 1 {
				t.Fatalf("Got %d answers, expected 1", len(w.got.Answer))
			}

			a, ok := w.got.Answer[0].(*dns.A)

			if !ok {
				t.Fatalf("Answer is %T, expected *dns.A", w.got.Answer[0])
			}

			if !a.A.Equal(net.IPv4zero) {
				t.Errorf("Answer = %v, expected 0.0.0.0", a.A)
			}
		})
	}

	if up.calls != 0 {
		t.Errorf("Upstream called %d times, expected 0", up.calls)
	}
}

func TestLogsClientNameAndBlockedFlag(t *testing.T) {
	var lines []string
	logf := func(format string, args ...any) {
		lines = append(lines, fmt.Sprintf(format, args...))
	}
	up := &fakeUpstream{}
	h := NewHandler(fakeMatcher{"ads.example.com.": true}, up.Resolve, logf)
	w := &fakeWriter{}
	h(w, makeQuery("ads.example.com.", dns.TypeA))

	if w.got == nil {
		t.Fatal("No response was written")
	}

	if !w.got.RecursionAvailable {
		t.Errorf("RecursionAvailable was given as false, expected true")
	}

	if len(lines) == 0 {
		t.Fatal("Nothing was logged")
	}
	for _, want := range []string{"10.10.10.78", "ads.example.com.", "Type: A", "Blocked: true"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("Log line %q is missing %q", lines[0], want)
		}
	}

	if up.calls != 0 {
		t.Errorf("Upstream called %d times, expected 0", up.calls)
	}
}
