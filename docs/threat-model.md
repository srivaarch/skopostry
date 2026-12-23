# Threat Model

## 1. Skopostry's Purpose
Skopostry is a DNS-filtering gateway for Linux, sitting between its Wi-Fi clients and the main router. Its intended purpose is to provide network visibility, enhance clarity, and declutter connections, by utilizing extensive DNS filtering and analytics.

## 2. Skopostry's Assets
Data such as a list of devices accessing the gateway, and DNS query logs and connection metadata (source device, destination, time, bytes, etc.) are collected and displayed to the user in order to provide an insight as to what activity is occurring between the Internet, the machine as the gateway, and the device. This data is locally retained for 7 days (configurable) on the machine and will not be shared, in order to protect the privacy of the devices usage to the users choice of configuration. Additionally, the logs themselves will be protected with file permissions for admin users only, as they are an asset for the respective history for each device.

## 3. Skopostry's Adversaries
- Ad and tracker networks (track websites and habits, build advertisement profiles)
- Malware and phishing domains (steal personally identifiable information, deceptive fraudulent practices)
- A compromised device on the machine's Wi-Fi (scan other devices, spread malware, access resources)
- A nearby attacker trying to join the Wi-Fi (monitor traffic, tamper with other files or devices)
- A personally targeted attacker (out of scope; targets devices, compromises accounts) 

## 4. Attack Surface
|Surface|Reachability|Control|Status|
|---|---|---|---|
|SSH|Main LAN-side only|Key-only authorization: nftables input chain allows port 22 only from eth0 and 192.168.1.0/24|Key-only authorization: done + verified, sshd still does listen on all interfaces, so the firewall is the control|
|Port 53|Machine's Wi-Fi only|Input chain allows port 53 from wlan0 only, and forwarder binds to that interface|Input chain: done, Forwarder bind: done + verified|
|DHCP (UDP 67)*|Wi-Fi side only|Bind to Wi-Fi interface only, with a bounded lease pool, and input chain allows UDP 67 only from wlan0|done, bound to wlan0 with a pool of 50|
|Wi-Fi Access Point (WAP)|Anyone in range|WPA2/WPA3 & Strong passphrase|done (WPA2-PSK), and persists at boot through a systemd unit, WPA3 is also planned|
|Dashboard|Main LAN side only|Password hash, TLS, rate limits|planned|
|Lateral movement from Wi-Fi clients to main LAN|Wi-Fi clients|Forwarding rule drops Wi-Fi traffic to private address ranges (RFC1918), preventing access to main LAN devices while permitting internet access|done + verified|
|Wi-Fi clients reaching the machine itself|Wi-Fi clients|Input chain allowing only DHCP, DNS and ICMP from wlan0 with a default drop|done + verified|
|Client to client traffic between the same network|clients communicate directly without going through machine's forwarding|ap_isolate=1 in hostapd conf so direct communication is not allowed|planned|

*DHCP does not have authentication, so unauthorized devices could obtain leases, causing lease exhaustion or unauthorized DHCP activity.

## 5. Trust Boundaries
- The main LAN side is trusted, as SSH and admin access will be found here.
- The machine's Wi-Fi is semi-trusted, and users can access DHCP, DNS, and the Internet. However, SSH or admin access is not permitted.
- The internet will remain untrusted.
- Wi-Fi clients cannot reach main LAN devices.

## 6. Current Limitations
- IPv6 is disabled by design, as it is not advertised and forwarded IPv6 traffic is dropped. 
- Apps with hardcoded DoT/DoH bypass DNS filtering entirely.
- MAC randomization weakens per-device identity, as the identifier will change. 
- Ads using the same domain as the content supplied by the domain cannot be blocked by DNS, as it would result in the content also being blocked. 
- Encrypted traffic prevents showing the content of actual data, but details like destination IPs and ports can still be visible. 
- Connections using pure IP addresses bypass DNS filtering as it does not require DNS resolutions.
- The machine being the single gate in and out leaves it as the single point of failure in the network.
- iCloud Private Relay or similar services could bypass DNS filtering, but is currently unverified.

## 7. Failure Modes
- For a forwarder crash, 'systemd' auto-restarts it, and a health check will be performed on the machine.
- A bad blocklist update will result in a rollback to the previously saved list.
- Broken sites will warrant a per-domain list along with a view for the reason of each block.
- Log storage will have a defined limit to prevent filling the disk, and DNS forwarding will still work normally.
- SQLite Write-Ahead Logging (WAL) will be enabled to improve reliability, but a sudden power loss will still result in recent logs being lost.
- The usage of SD cards as storage may introduce a risk of corruption due to frequent writes.
- A rollback script will restore the previous DNS configuration and remove the currently applied nftable rules in order to restore normal operation.
- The gateway will fail open for traffic not relying on DNS filtering. If the forwarder crashes, new DNS lookups will fail, but existing connections and hardcoded IP traffic will still work due to NAT being active.

## 8. Future Work
- Per-device and per-domain DNS rules, where queries are forwarded to a resolver outside the system, which would exempt that data from being fully local (ControlD).
- IPv6 support, DoH/DoT bypass handling, and anomaly detection.
- Improve the current log writing from the system SD to an external SSD for better storage operation.