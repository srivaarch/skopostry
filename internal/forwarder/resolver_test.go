package forwarder

import (
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func waitReady(t *testing.T, ch <-chan struct{}) {
	t.Helper()

	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("Server did not successfully start")
	}
}

func TestResolverWithTCPWhenTruncated(t *testing.T) {
	mux := dns.NewServeMux()
	mux.HandleFunc(".", func(w dns.ResponseWriter, r *dns.Msg) {
		resp := new(dns.Msg)
		resp.SetReply(r)

		if w.LocalAddr().Network() == "udp" {
			resp.Truncated = true
		} else {
			resp.Answer = append(resp.Answer, &dns.A{
				Hdr: dns.RR_Header{
					Name:   r.Question[0].Name,
					Rrtype: dns.TypeA,
					Class:  dns.ClassINET,
					Ttl:    60,
				},
				A: net.ParseIP("1.2.3.4").To4(),
			})
		}
		_ = w.WriteMsg(resp)
	})

	tcpListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcpListener.Close()

	port := tcpListener.Addr().(*net.TCPAddr).Port

	udpPacketConn, err := net.ListenPacket("udp", net.JoinHostPort("127.0.0.1", fmt.Sprint(port)))
	if err != nil {
		t.Fatal(err)
	}
	defer udpPacketConn.Close()

	tcpReady := make(chan struct{})
	udpReady := make(chan struct{})

	tcpServer := &dns.Server{
		Listener: tcpListener,
		Handler:  mux,
		NotifyStartedFunc: func() {
			close(tcpReady)
		},
	}
	udpServer := &dns.Server{
		PacketConn: udpPacketConn,
		Handler:    mux,
		NotifyStartedFunc: func() {
			close(udpReady)
		},
	}

	go func() {
		_ = tcpServer.ActivateAndServe()
	}()

	go func() {
		_ = udpServer.ActivateAndServe()
	}()

	waitReady(t, tcpReady)
	waitReady(t, udpReady)

	defer tcpServer.Shutdown()
	defer udpServer.Shutdown()

	addr := net.JoinHostPort("127.0.0.1", fmt.Sprint(port))
	resolver := NewResolver(addr, 2*time.Second)
	query := new(dns.Msg)
	query.SetQuestion("example.com.", dns.TypeA)
	resp, err := resolver(query)
	if err != nil {
		t.Fatalf("Resolver returned error: %v", err)
	}

	if resp == nil {
		t.Fatal("Resolver returned a nil response")
	}

	if resp.Truncated {
		t.Error("Expected a full response, but received a truncated response.")
	}

	if len(resp.Answer) != 1 {
		t.Fatalf("Received %d answers, expected 1", len(resp.Answer))
	}

	a, ok := resp.Answer[0].(*dns.A)
	if !ok {
		t.Fatalf("Answer is %T, expected *dns.A", resp.Answer[0])
	}

	if !a.A.Equal(net.ParseIP("1.2.3.4")) {
		t.Errorf("Answer = %v, expected 1.2.3.4", a.A)
	}
}

func TestResolverWithUDPWhenNotTruncated(t *testing.T) {
	udpListener, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udpListener.Close()

	var udpCalls atomic.Int32

	mux := dns.NewServeMux()
	mux.HandleFunc(".", func(w dns.ResponseWriter, r *dns.Msg) {
		udpCalls.Add(1)

		resp := new(dns.Msg)
		resp.SetReply(r)
		resp.Answer = append(resp.Answer, &dns.A{
			Hdr: dns.RR_Header{
				Name:   r.Question[0].Name,
				Rrtype: dns.TypeA,
				Class:  dns.ClassINET,
				Ttl:    60,
			},
			A: net.ParseIP("1.2.3.4").To4(),
		})
		_ = w.WriteMsg(resp)
	})

	ready := make(chan struct{})
	server := &dns.Server{
		PacketConn: udpListener,
		Handler:    mux,
		NotifyStartedFunc: func() {
			close(ready)
		},
	}

	go func() {
		_ = server.ActivateAndServe()
	}()

	waitReady(t, ready)
	defer server.Shutdown()

	addr := udpListener.LocalAddr().String()
	resolver := NewResolver(addr, 2*time.Second)
	query := new(dns.Msg)
	query.SetQuestion("example.com.", dns.TypeA)
	resp, err := resolver(query)
	if err != nil {
		t.Fatalf("Resolver returned error: %v", err)
	}

	if resp == nil {
		t.Fatal("Resolver returned nil response")
	}
	if resp.Truncated {
		t.Error("Expected a non-truncated response")
	}

	if len(resp.Answer) != 1 {
		t.Fatalf("Received %d answers, expected 1", len(resp.Answer))
	}
	if got := udpCalls.Load(); got != 1 {
		t.Errorf("UDP called %d times, expected 1", got)
	}
}

func TestResolverReturnsErrorWhenUpstreamUnavailable(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	addr := listener.Addr().String()
	listener.Close()
	resolver := NewResolver(addr, 500*time.Millisecond)

	query := new(dns.Msg)
	query.SetQuestion("example.com.", dns.TypeA)

	start := time.Now()

	resp, err := resolver(query)

	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Expected an error, received nil")
	}
	if resp != nil {
		t.Errorf("Expected a nil response, received %v", resp)
	}

	if elapsed > 2*time.Second {
		t.Errorf("Resolver took too long: %v", elapsed)
	}
}

func TestResolverTCPFallbackFails(t *testing.T) {
	udpListener, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udpListener.Close()

	tcpCheck, err := net.Listen("tcp", udpListener.LocalAddr().String())
	if err != nil {
		t.Fatalf("Could not verify if the TCP port was available: %v", err)
	}
	tcpCheck.Close()

	mux := dns.NewServeMux()
	mux.HandleFunc(".", func(w dns.ResponseWriter, r *dns.Msg) {
		resp := new(dns.Msg)
		resp.SetReply(r)
		resp.Truncated = true
		_ = w.WriteMsg(resp)
	})

	ready := make(chan struct{})
	server := &dns.Server{
		PacketConn: udpListener,
		Handler:    mux,
		NotifyStartedFunc: func() {
			close(ready)
		},
	}

	go func() {
		_ = server.ActivateAndServe()
	}()

	waitReady(t, ready)
	defer server.Shutdown()

	resolver := NewResolver(udpListener.LocalAddr().String(), 500*time.Millisecond)

	query := new(dns.Msg)
	query.SetQuestion("example.com.", dns.TypeA)

	start := time.Now()

	resp, err := resolver(query)

	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Expected TCP Fallback error, received nil")
	}
	if resp != nil {
		t.Errorf("Expected nil response, received %v", resp)
	}

	if elapsed > 2*time.Second {
		t.Errorf("Resolver took too long: %v", elapsed)
	}
}
