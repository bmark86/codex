package htmlutil

import (
	"fmt"
	"regexp"
	"strings"
)

// NodeType mirrors the net/html node types we care about.
type NodeType int

const (
	ErrorNode NodeType = iota
	TextNode
	DocumentNode
	ElementNode
)

// Node represents a simple HTML node tree.
type Node struct {
	Type        NodeType
	Data        string
	Attr        []Attribute
	Parent      *Node
	FirstChild  *Node
	NextSibling *Node
	PrevSibling *Node
}

// Attribute represents a tag attribute.
type Attribute struct {
	Key string
	Val string
}

// Parse converts raw HTML into a lightweight node tree.
func Parse(input []byte) (*Node, error) {
	content := string(input)
	root := &Node{Type: DocumentNode}
	stack := []*Node{root}

	pos := 0
	for pos < len(content) {
		idx := strings.Index(content[pos:], "<")
		if idx == -1 {
			addTextNode(stack[len(stack)-1], content[pos:])
			break
		}
		idx += pos
		if idx > pos {
			addTextNode(stack[len(stack)-1], content[pos:idx])
		}
		end := strings.Index(content[idx:], ">")
		if end == -1 {
			break
		}
		end += idx
		tagContent := strings.TrimSpace(content[idx+1 : end])
		pos = end + 1

		if strings.HasPrefix(tagContent, "!--") {
			continue
		}
		if strings.HasPrefix(tagContent, "/") {
			fields := strings.Fields(strings.TrimPrefix(tagContent, "/"))
			if len(fields) == 0 {
				continue
			}
			name := strings.ToLower(fields[0])
			for i := len(stack) - 1; i >= 1; i-- {
				if stack[i].Data == name {
					stack = stack[:i]
					break
				}
			}
			continue
		}

		selfClosing := strings.HasSuffix(tagContent, "/")
		if selfClosing {
			tagContent = strings.TrimSpace(strings.TrimSuffix(tagContent, "/"))
		}
		name, attrs, err := parseTag(tagContent)
		if err != nil {
			return nil, err
		}
		node := &Node{Type: ElementNode, Data: strings.ToLower(name), Attr: attrs}
		appendChild(stack[len(stack)-1], node)
		if !selfClosing && !isVoid(name) {
			stack = append(stack, node)
		}
	}
	return root, nil
}

func addTextNode(parent *Node, text string) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return
	}
	node := &Node{Type: TextNode, Data: trimmed}
	appendChild(parent, node)
}

func appendChild(parent, child *Node) {
	child.Parent = parent
	if parent.FirstChild == nil {
		parent.FirstChild = child
		return
	}
	current := parent.FirstChild
	for current.NextSibling != nil {
		current = current.NextSibling
	}
	child.PrevSibling = current
	current.NextSibling = child
}

var attrRegexp = regexp.MustCompile(`([a-zA-Z0-9:_-]+)(\s*=\s*("[^"]*"|'[^']*'|[^\s]+))?`)

func parseTag(tagContent string) (string, []Attribute, error) {
	parts := strings.Fields(tagContent)
	if len(parts) == 0 {
		return "", nil, fmt.Errorf("empty tag")
	}
	name := parts[0]
	attrs := []Attribute{}

	for _, match := range attrRegexp.FindAllStringSubmatch(tagContent[len(name):], -1) {
		if match[1] == "" {
			continue
		}
		val := ""
		if match[3] != "" {
			val = strings.Trim(match[3], "\"'")
		}
		attrs = append(attrs, Attribute{Key: strings.ToLower(match[1]), Val: val})
	}
	return name, attrs, nil
}

func isVoid(name string) bool {
	switch strings.ToLower(name) {
	case "br", "img", "meta", "link", "input", "hr", "area", "base", "col", "embed", "param", "source", "track", "wbr":
		return true
	default:
		return false
	}
}
