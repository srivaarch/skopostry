package blocklist

import "strings"

type node struct {
	blocked bool
	children map[string]*node
}

type Blocklist struct {
	root *node
}

func New() *Blocklist {
	return &Blocklist{root: &node{children: map[string]*node{}}}
}

func normalize(domain string) []string {
	domain = strings.ToLower(domain)
	domain = strings.TrimSuffix(domain, ".")

	if domain == "" {
		return nil
	}

	labels := strings.Split(domain, ".")
	retlabels := make([]string, len(labels))

	for i := 0; i < len(labels); i++ {
		retlabels[i] = labels[len(labels) - 1 - i]
	}

	return retlabels
}

func (b *Blocklist) Add(domain string) {
	labels := normalize(domain)

	if len(labels) == 0 {
		return
	}

	current := b.root

	for _, label := range labels {
		if current.children[label] == nil {
			current.children[label] = &node{
				children: map[string]*node{},
			}
		}

		current = current.children[label]
	}

	current.blocked = true
}

func (b *Blocklist) Blocked(domain string) bool {
	labels := normalize(domain)
	current := b.root

	for _, label := range labels {
		if current.blocked {
			return true
		}

		if current.children[label] == nil {
			return false
		}

		current = current.children[label]
	}

	return current.blocked
}