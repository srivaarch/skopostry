package blocklist

import (
	"bufio"
	"io"
	"net"
	"strings"
)

func Parse(r io.Reader) (*Blocklist, error) {
	bl := New()
	scanner := bufio.NewScanner(r)

	// Line reads from scanner and removes comments
	for scanner.Scan() {
		line := scanner.Text()
		line, _, _ = strings.Cut(line, "#")

		//Split line into separate fields and skip empty lines
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		// Adds the field to the blocklist but skips any fields that contain an IP element or reserved hostnames
		for _, field := range fields {
			label := strings.ToLower(strings.TrimSuffix(field, "."))
			if net.ParseIP(label) != nil {
				continue
			}
			if !(strings.Contains(label, ".")) || label == "localhost.localdomain" {
				continue
			}
			bl.Add(field)
		}
	}

	// Error warning check for the scanner
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return bl, nil
}
