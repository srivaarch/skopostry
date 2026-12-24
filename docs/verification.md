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
- **Raw Before Data:** 
```
ComputerName     : 10.10.10.1, RemoteAddress    : 10.10.10.1, RemotePort       : 22, InterfaceAlias   : Wi-Fi, SourceAddress    : 10.10.10.78, TcpTestSucceeded : True
```
- **Raw After Data:** 
```
WARNING: TCP connect to (10.10.10.1 : 22) failed, ComputerName           : 10.10.10.1, RemoteAddress          : 10.10.10.1, RemotePort             : 22, InterfaceAlias         : Wi-Fi, SourceAddress          : 10.10.10.78, PingSucceeded          : True, PingReplyDetails (RTT) : 6 ms, TcpTestSucceeded       : False
```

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
- **Raw Data:** 
```
Client: 127.0.0.1:59333, Name: example.com., Type: A, Blocked: true
example.com.    60  IN  A   0.0.0.0

Client: 127.0.0.1:62039, Name: www.example.com., Type: A, Blocked: true
www.example.com.    60  IN  A   0.0.0.0

Client: 127.0.0.1:55846, Name: github.com., Type: A, Blocked: false
github.com.     8   IN  A   172.170.96.146
```

## 6. DNS over UDP and TCP, with TCP fallback for truncated upstream replies

- **Claim:** The forwarder answers over both UDP and TCP, where TCP is used to retry a full answer when the upstream's UDP reply is truncated. Unreachable upstreams produce an error within the timeout interval.
- **Date:** 12-22-2026
- **Test:** Unit tests with local fake servers for truncated UDP then TCP, normal UDP (no TCP attempt), down upstream, and truncated UDP with TCP failing. The manual test used dnsq against the forwarder over UDP and TCP.
- **Result:** All tests successful, with 'example.com' getting 0.0.0.0 returned over both protocols, and 'github.com' also resolving over TCP.
- **Notes:** The manual test was performed on PC, not the gateway. Additionally, the forwarder does not yet shorten oversized replies to its own clients.

## 7. Gateway ignoring DNS on the main LAN side

- **Claim:** The forwarder listens only on the Wi-Fi interface address, so that the main LAN gets no DNS services.
- **Date:** 12-22-2026
- **Test:** From the laptop connected to the main LAN, attempt commands 'Test-NetConnection 192.168.1.197 -Port 53' and 'nslookup example.com 192.168.1.197' (where 192.168.1.197 is the machine's local address on the main LAN) and 'sudo ss -ulnp | grep ':53 ' on the machine
- **Result:** Test successful, TCP connect and nslookup failed along with the listener being bound to 10.10.10.1:53 only
- **Notes:** Pings are still successful (ICMP allowed on eth0), and IPv6 was not tested on eth0 for the machine.

## 8. Wi-Fi devices are filtered through the gateway

- **Claim:** A device connected by Wi-Fi to the gateway gets Skopostry as its DNS server through DHCP, making blocked names fail to load
- **Date:** 12-22-2026
- **Test:** Shorten the lease on DHCP to 5 mins and set the DNS option to 10.10.10.1, and load test websites on the iPhone client
- **Result:** Test successful, journalctl on the machine showed the phone's website requests + types (A/HTTPS), and the blocklist was functional and still worked after a reboot
- **Notes:** One device was tested with one test entry ('example.com') with a normal DNS profile configuration on the phone. Journal retention was also capped at 7 days to prevent the logs from piling.
```
[Journal]
MaxRetentionSec=7day
SystemMaxUse=200M
```

## 9. Forwarder restarts by systemd after a crash

- **Claim:** If the forwarder process abruptly stops, then systemd will restart it automatically and the DNS service will be back online
- **Date:** 12-23-2026
- **Test:** Run the command 'sudo systemctl -s SIGKILL skopostry', wait a few seconds, then check if skopostry is active with systemctl again
- **Result:** Test successful, restart was quick as browsing on the phone during the kill was a very short interruption.
- **Notes:** Only tested with SIGKILL, have not tested a hanging process or under heavy load. Health check has not been implemented yet as well.

## Unverified Claims

- Wi-Fi clients cannot reach other main LAN devices other than the router
- DNS filtering, as the forwarder is not active on the gateway yet
- Client behavior during a forwarder outage (non-DNS will still work)
- Truncating oversized replies to clients (not implemented yet)
- CNAME cloaking is not handled yet