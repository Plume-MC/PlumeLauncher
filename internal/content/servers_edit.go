package content

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func (m *Manager) loadServersDocument(instanceID string) (*serversDocument, string, bool, error) {
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return nil, "", false, err
	}
	path, err := resolveUnderGameDir(gameDir, "servers.dat")
	if err != nil {
		return nil, "", false, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &serversDocument{root: []nbtTag{}}, path, false, nil
		}
		return nil, "", false, err
	}
	if len(data) == 0 {
		return &serversDocument{root: []nbtTag{}}, path, false, nil
	}
	doc, err := parseServersDocument(data)
	if err != nil {
		return nil, "", false, ErrValidation
	}
	return doc, path, true, nil
}

func (d *serversDocument) listIndex() int {
	for i := range d.root {
		if d.root[i].Type == nbtList && d.root[i].Name == "servers" {
			return i
		}
	}
	return -1
}

func (d *serversDocument) listValue() (nbtListValue, int) {
	idx := d.listIndex()
	if idx < 0 {
		return nbtListValue{ElemType: nbtCompound, Items: []any{}}, -1
	}
	if list, ok := d.root[idx].Value.(nbtListValue); ok {
		return list, idx
	}
	return nbtListValue{ElemType: nbtCompound, Items: []any{}}, idx
}

func (d *serversDocument) putServersList(idx int, list nbtListValue) {
	if idx < 0 {
		d.root = append(d.root, nbtTag{Type: nbtList, Name: "servers", Value: list})
		return
	}
	d.root[idx].Value = list
}

func validateServerFields(name, address string) error {
	if name == "" || name != strings.TrimSpace(name) || len([]rune(name)) > 128 {
		return ErrValidation
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return ErrValidation
		}
	}
	if address == "" || len(address) > 255 {
		return ErrValidation
	}
	for _, r := range address {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return ErrValidation
		}
	}
	return nil
}

func setStringTag(tags []nbtTag, name, value string) []nbtTag {
	for i := range tags {
		if tags[i].Name == name && tags[i].Type == nbtString {
			tags[i].Value = value
			return tags
		}
	}
	return append(tags, nbtTag{Type: nbtString, Name: name, Value: value})
}

func writeFileAtomicLocal(path string, data []byte) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := f.Name()
	defer os.Remove(tmpPath)
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		d.Close()
	}
	return nil
}

func saveServersDocument(path string, doc *serversDocument, existed bool) error {
	data, err := doc.marshal()
	if err != nil {
		return err
	}
	if existed {
		if previous, err := os.ReadFile(path); err == nil {
			if err := os.WriteFile(path+".bak", previous, 0o644); err != nil {
				return err
			}
		}
	}
	return writeFileAtomicLocal(path, data)
}

// AddServer appends one entry to the multiplayer server list.
func (m *Manager) AddServer(instanceID, name, address string) error {
	if err := validateServerFields(name, address); err != nil {
		return err
	}
	doc, path, existed, err := m.loadServersDocument(instanceID)
	if err != nil {
		return err
	}
	list, idx := doc.listValue()
	list.ElemType = nbtCompound
	entry := []nbtTag{
		{Type: nbtString, Name: "name", Value: name},
		{Type: nbtString, Name: "ip", Value: address},
	}
	list.Items = append(list.Items, entry)
	doc.putServersList(idx, list)
	return saveServersDocument(path, doc, existed)
}

// UpdateServer changes the name/address of the entry at index, keeping
// every other tag on that entry untouched.
func (m *Manager) UpdateServer(instanceID string, index int, name, address string) error {
	if err := validateServerFields(name, address); err != nil {
		return err
	}
	doc, path, existed, err := m.loadServersDocument(instanceID)
	if err != nil {
		return err
	}
	list, idx := doc.listValue()
	if index < 0 || index >= len(list.Items) {
		return ErrNotFound
	}
	tags, ok := list.Items[index].([]nbtTag)
	if !ok {
		return ErrValidation
	}
	tags = setStringTag(tags, "name", name)
	tags = setStringTag(tags, "ip", address)
	list.Items[index] = tags
	doc.putServersList(idx, list)
	return saveServersDocument(path, doc, existed)
}

// RemoveServer deletes the entry at index from the server list.
func (m *Manager) RemoveServer(instanceID string, index int) error {
	doc, path, existed, err := m.loadServersDocument(instanceID)
	if err != nil {
		return err
	}
	list, idx := doc.listValue()
	if index < 0 || index >= len(list.Items) {
		return ErrNotFound
	}
	list.Items = append(list.Items[:index], list.Items[index+1:]...)
	doc.putServersList(idx, list)
	return saveServersDocument(path, doc, existed)
}
