package content

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
)

// Minimal NBT reader/writer for servers.dat. It keeps a generic tag tree
// so unknown tags survive a round trip untouched.

const (
	nbtEnd      = 0
	nbtByte     = 1
	nbtShort    = 2
	nbtInt      = 3
	nbtLong     = 4
	nbtFloat    = 5
	nbtDouble   = 6
	nbtByteArr  = 7
	nbtString   = 8
	nbtList     = 9
	nbtCompound = 10
	nbtIntArr   = 11
	nbtLongArr  = 12
)

type nbtTag struct {
	Type  byte
	Name  string
	Value any
}

type nbtListValue struct {
	ElemType byte
	Items    []any
}

type nbtReader struct {
	data []byte
	pos  int
}

func (r *nbtReader) read(n int) ([]byte, error) {
	if n < 0 || r.pos+n > len(r.data) {
		return nil, io.ErrUnexpectedEOF
	}
	b := r.data[r.pos : r.pos+n]
	r.pos += n
	return b, nil
}

func (r *nbtReader) byteVal() (byte, error) {
	b, err := r.read(1)
	if err != nil {
		return 0, err
	}
	return b[0], nil
}

func (r *nbtReader) utf() (string, error) {
	raw, err := r.read(2)
	if err != nil {
		return "", err
	}
	n := int(binary.BigEndian.Uint16(raw))
	b, err := r.read(n)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (r *nbtReader) value(typ byte) (any, error) {
	switch typ {
	case nbtByte:
		b, err := r.byteVal()
		return int8(b), err
	case nbtShort:
		raw, err := r.read(2)
		if err != nil {
			return nil, err
		}
		return int16(binary.BigEndian.Uint16(raw)), nil
	case nbtInt:
		raw, err := r.read(4)
		if err != nil {
			return nil, err
		}
		return int32(binary.BigEndian.Uint32(raw)), nil
	case nbtLong:
		raw, err := r.read(8)
		if err != nil {
			return nil, err
		}
		return int64(binary.BigEndian.Uint64(raw)), nil
	case nbtFloat:
		raw, err := r.read(4)
		if err != nil {
			return nil, err
		}
		return math.Float32frombits(binary.BigEndian.Uint32(raw)), nil
	case nbtDouble:
		raw, err := r.read(8)
		if err != nil {
			return nil, err
		}
		return math.Float64frombits(binary.BigEndian.Uint64(raw)), nil
	case nbtByteArr:
		raw, err := r.read(4)
		if err != nil {
			return nil, err
		}
		n := int(int32(binary.BigEndian.Uint32(raw)))
		return r.read(n)
	case nbtString:
		return r.utf()
	case nbtList:
		elemType, err := r.byteVal()
		if err != nil {
			return nil, err
		}
		raw, err := r.read(4)
		if err != nil {
			return nil, err
		}
		count := int(int32(binary.BigEndian.Uint32(raw)))
		if count < 0 {
			return nil, fmt.Errorf("negative nbt list length")
		}
		list := nbtListValue{ElemType: elemType, Items: make([]any, 0, count)}
		for i := 0; i < count; i++ {
			item, err := r.value(elemType)
			if err != nil {
				return nil, err
			}
			list.Items = append(list.Items, item)
		}
		return list, nil
	case nbtCompound:
		return r.compound()
	case nbtIntArr:
		raw, err := r.read(4)
		if err != nil {
			return nil, err
		}
		n := int(int32(binary.BigEndian.Uint32(raw)))
		if n < 0 {
			return nil, fmt.Errorf("negative nbt int array length")
		}
		out := make([]int32, n)
		for i := range out {
			raw, err := r.read(4)
			if err != nil {
				return nil, err
			}
			out[i] = int32(binary.BigEndian.Uint32(raw))
		}
		return out, nil
	case nbtLongArr:
		raw, err := r.read(4)
		if err != nil {
			return nil, err
		}
		n := int(int32(binary.BigEndian.Uint32(raw)))
		if n < 0 {
			return nil, fmt.Errorf("negative nbt long array length")
		}
		out := make([]int64, n)
		for i := range out {
			raw, err := r.read(8)
			if err != nil {
				return nil, err
			}
			out[i] = int64(binary.BigEndian.Uint64(raw))
		}
		return out, nil
	}
	return nil, fmt.Errorf("unknown nbt tag type %d", typ)
}

func (r *nbtReader) compound() ([]nbtTag, error) {
	tags := []nbtTag{}
	for {
		typ, err := r.byteVal()
		if err != nil {
			return nil, err
		}
		if typ == nbtEnd {
			return tags, nil
		}
		name, err := r.utf()
		if err != nil {
			return nil, err
		}
		value, err := r.value(typ)
		if err != nil {
			return nil, err
		}
		tags = append(tags, nbtTag{Type: typ, Name: name, Value: value})
	}
}

type nbtWriter struct {
	buf bytes.Buffer
}

func (w *nbtWriter) utf(s string) {
	_ = binary.Write(&w.buf, binary.BigEndian, uint16(len(s)))
	w.buf.WriteString(s)
}

func (w *nbtWriter) value(typ byte, value any) error {
	switch typ {
	case nbtByte:
		return w.buf.WriteByte(byte(value.(int8)))
	case nbtShort:
		return binary.Write(&w.buf, binary.BigEndian, value.(int16))
	case nbtInt:
		return binary.Write(&w.buf, binary.BigEndian, value.(int32))
	case nbtLong:
		return binary.Write(&w.buf, binary.BigEndian, value.(int64))
	case nbtFloat:
		return binary.Write(&w.buf, binary.BigEndian, math.Float32bits(value.(float32)))
	case nbtDouble:
		return binary.Write(&w.buf, binary.BigEndian, math.Float64bits(value.(float64)))
	case nbtByteArr:
		b := value.([]byte)
		if err := binary.Write(&w.buf, binary.BigEndian, int32(len(b))); err != nil {
			return err
		}
		_, err := w.buf.Write(b)
		return err
	case nbtString:
		w.utf(value.(string))
		return nil
	case nbtList:
		list := value.(nbtListValue)
		if err := w.buf.WriteByte(list.ElemType); err != nil {
			return err
		}
		if err := binary.Write(&w.buf, binary.BigEndian, int32(len(list.Items))); err != nil {
			return err
		}
		for _, item := range list.Items {
			if err := w.value(list.ElemType, item); err != nil {
				return err
			}
		}
		return nil
	case nbtCompound:
		return w.compound(value.([]nbtTag))
	case nbtIntArr:
		arr := value.([]int32)
		if err := binary.Write(&w.buf, binary.BigEndian, int32(len(arr))); err != nil {
			return err
		}
		for _, v := range arr {
			if err := binary.Write(&w.buf, binary.BigEndian, v); err != nil {
				return err
			}
		}
		return nil
	case nbtLongArr:
		arr := value.([]int64)
		if err := binary.Write(&w.buf, binary.BigEndian, int32(len(arr))); err != nil {
			return err
		}
		for _, v := range arr {
			if err := binary.Write(&w.buf, binary.BigEndian, v); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("unknown nbt tag type %d", typ)
}

func (w *nbtWriter) compound(tags []nbtTag) error {
	for _, tag := range tags {
		if err := w.buf.WriteByte(tag.Type); err != nil {
			return err
		}
		w.utf(tag.Name)
		if err := w.value(tag.Type, tag.Value); err != nil {
			return err
		}
	}
	return w.buf.WriteByte(nbtEnd)
}

// serversDocument is the parsed root compound of servers.dat.
type serversDocument struct {
	root []nbtTag
}

func parseServersDocument(data []byte) (*serversDocument, error) {
	r := &nbtReader{data: data}
	typ, err := r.byteVal()
	if err != nil {
		return nil, err
	}
	if typ != nbtCompound {
		return nil, fmt.Errorf("servers.dat root is not a compound")
	}
	if _, err := r.utf(); err != nil {
		return nil, err
	}
	root, err := r.compound()
	if err != nil {
		return nil, err
	}
	return &serversDocument{root: root}, nil
}

func (d *serversDocument) marshal() ([]byte, error) {
	w := &nbtWriter{}
	if err := w.buf.WriteByte(nbtCompound); err != nil {
		return nil, err
	}
	w.utf("")
	if err := w.compound(d.root); err != nil {
		return nil, err
	}
	return w.buf.Bytes(), nil
}

func (d *serversDocument) serversList() *nbtListValue {
	for i := range d.root {
		if d.root[i].Type == nbtList && d.root[i].Name == "servers" {
			if list, ok := d.root[i].Value.(nbtListValue); ok {
				return &list
			}
		}
	}
	return nil
}

func entryFromCompound(tags []nbtTag) ServerEntry {
	var e ServerEntry
	for _, tag := range tags {
		switch tag.Name {
		case "name":
			if s, ok := tag.Value.(string); ok {
				e.Name = s
			}
		case "ip":
			if s, ok := tag.Value.(string); ok {
				e.Address = s
			}
		case "acceptTextures":
			if b, ok := tag.Value.(int8); ok {
				e.AcceptTextures = b != 0
			}
		case "icon":
			if _, ok := tag.Value.([]byte); ok {
				e.HasIcon = true
			}
		}
	}
	return e
}

// ListServers reads the multiplayer server list from servers.dat. A
// missing file scans as an empty list.
func (m *Manager) ListServers(instanceID string) ([]ServerEntry, error) {
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return nil, err
	}
	path, err := resolveUnderGameDir(gameDir, "servers.dat")
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []ServerEntry{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []ServerEntry{}, nil
	}
	doc, err := parseServersDocument(data)
	if err != nil {
		return nil, ErrValidation
	}
	list := doc.serversList()
	if list == nil {
		return []ServerEntry{}, nil
	}
	entries := make([]ServerEntry, 0, len(list.Items))
	for _, item := range list.Items {
		if tags, ok := item.([]nbtTag); ok {
			entries = append(entries, entryFromCompound(tags))
		}
	}
	return entries, nil
}
