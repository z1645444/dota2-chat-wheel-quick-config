// Package vdf implements a minimal Valve KeyValues (VDF) parser and the
// canonical formatter for Dota 2 convar files (.vcfg).
package vdf

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Node is a single KeyValues entry: either a string value or a block of children.
type Node struct {
	Key      string
	Value    string
	IsBlock  bool
	Children []*Node
}

// FindChild returns the first direct child with an exactly matching key.
func (n *Node) FindChild(key string) *Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		if c.Key == key {
			return c
		}
	}
	return nil
}

// FindChildFold returns the first direct child whose key matches case-insensitively.
// Valve KeyValues keys are case-insensitive, and Steam files mix casing
// (e.g. "AppState" vs "appstate", "MostRecent" vs "mostrecent").
func (n *Node) FindChildFold(key string) *Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		if strings.EqualFold(c.Key, key) {
			return c
		}
	}
	return nil
}

// ChildValue returns the string value of a direct child (case-insensitive), or "".
func (n *Node) ChildValue(key string) string {
	if c := n.FindChildFold(key); c != nil && !c.IsBlock {
		return c.Value
	}
	return ""
}

// Parse parses KeyValues text (with Valve escape sequences such as \\ and \")
// into a synthetic root node whose children are the top-level entries.
func Parse(data []byte) (*Node, error) {
	return parse(data, true)
}

// ParseLiteral parses KeyValues text without interpreting backslash escapes, as
// used by Dota 2 keybind files where a literal backslash key is written "\".
func ParseLiteral(data []byte) (*Node, error) {
	return parse(data, false)
}

func parse(data []byte, escapes bool) (*Node, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	p := &parser{src: data, escapes: escapes}
	root := &Node{IsBlock: true}
	if err := p.parseBlock(root, 0); err != nil {
		return nil, err
	}
	return root, nil
}

type parser struct {
	src     []byte
	pos     int
	escapes bool
}

const maxDepth = 64

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokString
	tokOpen
	tokClose
)

func (p *parser) skipSpace() {
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			p.pos++
		case c == '/' && p.pos+1 < len(p.src) && p.src[p.pos+1] == '/':
			for p.pos < len(p.src) && p.src[p.pos] != '\n' {
				p.pos++
			}
		default:
			return
		}
	}
}

func (p *parser) next() (tokenKind, string, error) {
	p.skipSpace()
	if p.pos >= len(p.src) {
		return tokEOF, "", nil
	}
	c := p.src[p.pos]
	switch c {
	case '{':
		p.pos++
		return tokOpen, "", nil
	case '}':
		p.pos++
		return tokClose, "", nil
	case '"':
		p.pos++
		var sb strings.Builder
		for p.pos < len(p.src) {
			ch := p.src[p.pos]
			switch ch {
			case '"':
				p.pos++
				return tokString, sb.String(), nil
			case '\\':
				if !p.escapes {
					sb.WriteByte(ch)
					p.pos++
					continue
				}
				if p.pos+1 >= len(p.src) {
					return tokEOF, "", errors.New("vdf: dangling escape")
				}
				esc := p.src[p.pos+1]
				switch esc {
				case 'n':
					sb.WriteByte('\n')
				case 't':
					sb.WriteByte('\t')
				case 'r':
					sb.WriteByte('\r')
				case '\\':
					sb.WriteByte('\\')
				case '"':
					sb.WriteByte('"')
				default:
					// Windows paths in Steam files are escaped as \\ ; keep unknown escapes verbatim.
					sb.WriteByte('\\')
					sb.WriteByte(esc)
				}
				p.pos += 2
			default:
				sb.WriteByte(ch)
				p.pos++
			}
		}
		return tokEOF, "", errors.New("vdf: unterminated string")
	default:
		start := p.pos
		for p.pos < len(p.src) {
			ch := p.src[p.pos]
			if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' || ch == '{' || ch == '}' || ch == '"' {
				break
			}
			p.pos++
		}
		return tokString, string(p.src[start:p.pos]), nil
	}
}

func (p *parser) parseBlock(parent *Node, depth int) error {
	if depth > maxDepth {
		return errors.New("vdf: nesting too deep")
	}
	for {
		kind, key, err := p.next()
		if err != nil {
			return err
		}
		switch kind {
		case tokEOF:
			if depth != 0 {
				return errors.New("vdf: unexpected end of input, missing '}'")
			}
			return nil
		case tokClose:
			if depth == 0 {
				return errors.New("vdf: unexpected '}'")
			}
			return nil
		case tokOpen:
			return errors.New("vdf: unexpected '{' without key")
		}

		vkind, val, err := p.next()
		if err != nil {
			return err
		}
		switch vkind {
		case tokString:
			parent.Children = append(parent.Children, &Node{Key: key, Value: val})
		case tokOpen:
			child := &Node{Key: key, IsBlock: true}
			if err := p.parseBlock(child, depth+1); err != nil {
				return err
			}
			parent.Children = append(parent.Children, child)
		default:
			return fmt.Errorf("vdf: key %q has no value", key)
		}
	}
}

// ParseConvars extracts the "config" -> "convars" key/value map from a .vcfg file
// and reports the line ending it uses ("\r\n" or "\n").
func ParseConvars(data []byte) (map[string]string, string, error) {
	root, err := Parse(data)
	if err != nil {
		return nil, "", err
	}
	config := root.FindChildFold("config")
	if config == nil || !config.IsBlock {
		return nil, "", errors.New("vdf: missing \"config\" block")
	}
	block := config.FindChildFold("convars")
	if block == nil || !block.IsBlock {
		return nil, "", errors.New("vdf: missing \"convars\" block")
	}
	convars := make(map[string]string, len(block.Children))
	for _, c := range block.Children {
		if !c.IsBlock {
			convars[c.Key] = c.Value
		}
	}
	eol := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		eol = "\r\n"
	}
	return convars, eol, nil
}

var vdfEscaper = strings.NewReplacer(
	`\`, `\\`,
	`"`, `\"`,
	"\n", `\n`,
	"\t", `\t`,
	"\r", `\r`,
)

func escape(s string) string {
	return vdfEscaper.Replace(s)
}

func formatNode(b *bytes.Buffer, n *Node, depth int, eol string) {
	indent := strings.Repeat("\t", depth)
	if !n.IsBlock {
		b.WriteString(indent + "\"" + escape(n.Key) + "\"\t\t\"" + escape(n.Value) + "\"" + eol)
		return
	}
	b.WriteString(indent + "\"" + escape(n.Key) + "\"" + eol)
	b.WriteString(indent + "{" + eol)
	for _, c := range n.Children {
		formatNode(b, c, depth+1, eol)
	}
	b.WriteString(indent + "}" + eol)
}

// FormatConvars renders convars in the exact layout Dota 2 writes: tab
// indentation, two tabs between key and value, keys in ASCII order.
func FormatConvars(convars map[string]string, eol string) []byte {
	if eol == "" {
		eol = "\n"
	}
	keys := make([]string, 0, len(convars))
	for k := range convars {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	children := make([]*Node, 0, len(keys))
	for _, k := range keys {
		children = append(children, &Node{Key: k, Value: convars[k]})
	}
	root := &Node{
		Key:     "config",
		IsBlock: true,
		Children: []*Node{
			{Key: "convars", IsBlock: true, Children: children},
		},
	}

	var b bytes.Buffer
	formatNode(&b, root, 0, eol)
	return b.Bytes()
}

// UpdateConvars parses original as VDF, updates or inserts keys inside
// "config" -> "convars" (matching existing keys case-insensitively), sorts the
// convars block in ASCII order, and preserves all sibling and top-level blocks.
func UpdateConvars(original []byte, updates map[string]string, defaultEOL string) ([]byte, error) {
	eol := defaultEOL
	if eol == "" {
		eol = "\n"
	}
	if bytes.Contains(original, []byte("\r\n")) {
		eol = "\r\n"
	} else if bytes.Contains(original, []byte("\n")) {
		eol = "\n"
	}

	root, err := Parse(original)
	if err != nil {
		return nil, err
	}
	config := root.FindChildFold("config")
	if config == nil || !config.IsBlock {
		return nil, errors.New("vdf: missing \"config\" block")
	}
	convars := config.FindChildFold("convars")
	if convars == nil || !convars.IsBlock {
		return nil, errors.New("vdf: missing \"convars\" block")
	}

	updateKeys := make([]string, 0, len(updates))
	for k := range updates {
		updateKeys = append(updateKeys, k)
	}
	sort.Strings(updateKeys)

	byLower := make(map[string]string, len(updates))
	for _, k := range updateKeys {
		byLower[strings.ToLower(k)] = updates[k]
	}

	children := make([]*Node, 0, len(convars.Children)+len(updates))
	seen := make(map[string]bool, len(updates))
	for _, c := range convars.Children {
		if c.IsBlock {
			children = append(children, c)
			continue
		}
		lk := strings.ToLower(c.Key)
		if val, ok := byLower[lk]; ok {
			if seen[lk] {
				continue
			}
			seen[lk] = true
			c.Value = val
		}
		children = append(children, c)
	}
	for _, k := range updateKeys {
		lk := strings.ToLower(k)
		if !seen[lk] {
			seen[lk] = true
			children = append(children, &Node{Key: k, Value: updates[k]})
		}
	}
	sort.Slice(children, func(i, j int) bool {
		return children[i].Key < children[j].Key
	})
	convars.Children = children

	var b bytes.Buffer
	for _, c := range root.Children {
		formatNode(&b, c, 0, eol)
	}
	return b.Bytes(), nil
}
