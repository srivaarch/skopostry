# Verification Log

Test environment: Raspberry Pi 4B running Debian 13 trixie as the gateway, Windows 11 laptop & iOS 26 iPhone as the test clients.

Each entry shows a record of the claim from the threat model, the test used, and the result of the test.

## 1. Wi-Fi clients cannot access SSH into the gateway

- **Claim:** nftables input chain sufficiently blocks Wi-Fi clients from accessing the gateway's SSH port.
- **Date:** 12-19-2026
- **Test:** In a powershell window from the laptop connected to the gateway's Wi-Fi (Source 10.10.10.78), enter 'Test-NetConnection 10.10.10.1 -Port 22' before and after loading the input chain.
- **Before:** TcpTestSucceeded: True
- **After:** TcpTestSucceeded: False
- **Notes:** SSH to 192.169.1.197 (machine's address) from the main LAN still works normally. This test was performed over IPv4, as IPv6 is not currently offered on the Wi-Fi network.
- **Raw Before Data:** ComputerName     : 10.10.10.1, RemoteAddress    : 10.10.10.1, RemotePort       : 22, InterfaceAlias   : Wi-Fi, SourceAddress    : 10.10.10.78, TcpTestSucceeded : True
- **Raw After Data:** WARNING: TCP connect to (10.10.10.1 : 22) failed, ComputerName           : 10.10.10.1, RemoteAddress          : 10.10.10.1, RemotePort             : 22, InterfaceAlias         : Wi-Fi, SourceAddress          : 10.10.10.78, PingSucceeded          : True, PingReplyDetails (RTT) : 6 ms, TcpTestSucceeded       : False

## 2. Wi-Fi clients cannot reach main LAN devices

- **Claim:** Forward chain drops Wi-Fi traffic to private address ranges.
- **Date:** 12-19-2026
- **Test:** From a mobile browser on the gateway's Wi-Fi, attempt to access the admin page (192.169.1.1).
- **Result:** Test successful, as the page did not load on the device ('server stopped responding').
- **Notes:** Only tested against one LAN device, being the main router.

## 3. No IPv6 on the network

- **Claim:** Wi-Fi clients will currently have no IPv6 connectivity.
- **Date:** 12-19-2026
- **Test:** Connect to test-ipv6.com on a browser connected to the gateway's Wi-Fi.
- **Result:** Test successful, 0/10 IPv6 tests passed.
- **Raw Data:** Test with IPv4 DNS record: ok, Test with IPv6 DNS record: bad, Test with Dual Stack DNS record: ok, Test with Dual Stack DNS and large packet: ok, Test IPv6 large packet: bad, Test if your ISP's DNS server uses IPv6: bad, Find IPv4 Service Provider: ok, Find IPv6 Service Provider: bad

## 4. Wi-Fi service is automatically operational at bootup

- **Claim:** hostapd, dnsmasq, and nftables start automatically after a reboot.
- **Date:** 12-19-2026
- **Test:** sudo reboot on the machine, either directly or through SSH
- **Result:** Network was visible and auto-connected on laptop and iPhone, and command 'systemctl is-active skopostry-hostapd dnsmasq nftables' returned active for all three.
- **Fix:** NetworkManager had a default saved radio state which would override the soft lock for Wi-Fi after hostapd started, and the command 'nmcli radio wifi on' was used to keep it persistently on.

## 5. DNS handling and forwarder blocking for given names

- **Claim:** Blocked names get 0.0.0.0 and don't reach the upstream, and allowed names successfully resolve.
- **Date:** 12-21-2026
- **Test:** dnsq used against a singular entry list, along with the unit tests
- **Result:** Test successful, manual DNS testing confirmed both blocked and allowed names along with verified unit tests
- **Raw Data:** [(Client: 127.0.0.1:59333, Name: example.com., Type: A, Blocked: true), (;; opcode: QUERY, status: NOERROR, id: 54237 ;; flags: qr rd ra; QUERY: 1, ANSWER: 1, AUTHORITY: 0, ADDITIONAL: 0 ;; QUESTION SECTION: ;example.com.   IN       A ;; ANSWER SECTION: example.com.    60      IN      A       0.0.0.0)], [(Client: 127.0.0.1:62039, Name: www.example.com., Type: A, Blocked: true), (;; opcode: QUERY, status: NOERROR, id: 16179 ;; flags: qr rd ra; QUERY: 1, ANSWER: 1, AUTHORITY: 0, ADDITIONAL: 0 ;; QUESTION SECTION: ;www.example.com.       IN       A ;; ANSWER SECTION: www.example.com.        60      IN      A       0.0.0.0)], [(Client: 127.0.0.1:55846, Name: github.com., Type: A, Blocked: false), (;; opcode: QUERY, status: NOERROR, id: 54529
;; flags: qr rd ra; QUERY: 1, ANSWER: 1, AUTHORITY: 0, ADDITIONAL: 0 ;; QUESTION SECTION: ;github.com.    IN       A ;; ANSWER SECTION: github.com.     8       IN      A       172.170.96.146)]

## Unverified Claims

- Wi-Fi clients cannot reach other main LAN devices other than the router
- DNS filtering, as the forwarder is not active on the gateway yet
- Defined behavior if/when the forwarder crashes
- TCP listener functionality, truncation, & oversized DNS responses