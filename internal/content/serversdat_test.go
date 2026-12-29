package content

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func appendUTF(buf *bytes.Buffer, s string) {
	_ = binary.Write(buf, binary.BigEndian, uint16(len(s)))
	buf.WriteString(s)
}

func appendStringTag(buf *bytes.Buffer, name, value string) {
	buf.WriteByte(nbtString)
	appendUTF(buf, name)
	appendUTF(buf, value)
}

// handcraftedServersDat builds a minimal servers.dat without using the
// production writer, so parse tests stay independent of it.
func handcraftedServersDat() []byte {
	var buf bytes.Buffer
	buf.WriteByte(nbtCompound)
	appendUTF(&buf, "")
	buf.WriteByte(nbtList)
	appendUTF(&buf, "servers")
	buf.WriteByte(nbtCompound)
	_ = binary.Write(&buf, binary.BigEndian, int32(2))

	// Entry 1: name, ip, acceptTextures, plus an unknown extra tag.
	appendStringTag(&buf, "name", "Example SMP")
	appendStringTag(&buf, "ip", "play.example.com:25565")
	buf.WriteByte(nbtByte)
	appendUTF(&buf, "acceptTextures")
	buf.WriteByte(1)
	appendStringTag(&buf, "motd", "unknown field must survive")
	buf.WriteByte(nbtEnd)

	// Entry 2: minimal.
	appendStringTag(&buf, "name", "Local")
	appendStringTag(&buf, "ip", "127.0.0.1")
	buf.WriteByte(nbtEnd)

	// Unknown root-level tag that must survive edits.
	buf.WriteByte(nbtInt)
	appendUTF(&buf, "futureRootTag")
	_ = binary.Write(&buf, binary.BigEndian, int32(42))

	buf.WriteByte(nbtEnd)
	return buf.Bytes()
}

func TestListServersParsesEntries(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	if err := os.WriteFile(filepath.Join(gameDir, "servers.dat"), handcraftedServersDat(), 0o644); err != nil {
		t.Fatal(err)
	}

	entries, err := mgr.ListServers(id)
	if err != nil {
		t.Fatalf("ListServers: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %+v, want 2", entries)
	}
	if entries[0].Name != "Example SMP" || entries[0].Address != "play.example.com:25565" || !entries[0].AcceptTextures {
		t.Errorf("entry 0 = %+v", entries[0])
	}
	if entries[1].Name != "Local" || entries[1].Address != "127.0.0.1" {
		t.Errorf("entry 1 = %+v", entries[1])
	}
}

func TestListServersMissingFileIsEmpty(t *testing.T) {
	mgr, id, _ := fixtureManager(t)
	entries, err := mgr.ListServers(id)
	if err != nil {
		t.Fatalf("ListServers: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries = %+v, want empty", entries)
	}
}
