package analysis

import (
	"encoding/binary"
	"testing"
)

func spawnFixture(eid, hashC, hashA, hashB uint32) []byte {
	data := make([]byte, 84)
	copy(data[16:20], []byte{0x61, 0x73, 0x85, 0xFE})
	binary.LittleEndian.PutUint32(data[4:8], eid)
	binary.LittleEndian.PutUint32(data[72:76], hashC)
	binary.LittleEndian.PutUint32(data[76:80], hashA)
	binary.LittleEndian.PutUint32(data[80:84], hashB)
	return data
}

func TestSpawnIdentification(t *testing.T) {
	tests := []struct {
		name    string
		c, a, b uint32
		want    string
	}{
		{"mute", 0, 0x2D1E3A9A, 0, "Mute Jammer"},
		{"frost", 0, 0x2D1AAB9A, 0, "Frost Welcome Mat"},
		{"bandit", 0, 0xD2F8F39A, 0, "Bandit Battery"},
		{"goyo", 0, 0xFC72B39A, 0, "Goyo Canister"},
		{"nitro", 0, 0x2D1E3B16, 0, "Nitro Cell"},
		{"azami", 0, 0x9B72AE9A, 0, "Azami Kiba Barrier"},
		{"drone", 0, 0xF6E54772, 0, "Drone"},
		{"projectile", 0, projectileVfxHash, 0, "vfx-projectile"},
		{"shared shield drone hash remains unknown", 0, 0x1CA56E9A, 0, ""},
		{"mira pair", 0, 0x1CA56E9A, 0x2D1DAE35, "Mira Black Mirror"},
		{"pair beats single", 0x45324600, 0x1CA56E9A, 0x2D1DAE35, "Mira Black Mirror"},
		{"alibi at correct offset", 0x45324600, 0, 0, "Alibi Prisma"},
		{"alibi at wrong offset", 0, 0x45324600, 0, ""},
		{"ads pair", 0, 0x133B519A, 0x2D1C4FB2, "Jäger ADS"},
		{"melusi pair", 0, 0x133B519A, 0x4F01B6B2, "Melusi Banshee"},
		{"thunderbird pair", 0, 0x133B519A, 0x0CC9B9B2, "Thunderbird Kóna Station"},
		{"unknown pair", 0, 0x133B519A, 0, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data := append(spawnFixture(42, tc.c, tc.a, tc.b), make([]byte, 44)...)
			got := ExtractSpawnGadgetHashes(data, nil)
			if got[42] != tc.want {
				t.Fatalf("got %q, want %q", got[42], tc.want)
			}
		})
	}
}

func TestSpawnExactBoundaries(t *testing.T) {
	data := spawnFixture(42, 0, 0x2D1E3A9A, 0)
	if got := ExtractSpawnGadgetHashes(data[:80], nil)[42]; got != "Mute Jammer" {
		t.Fatalf("complete hashA at EOF: got %q", got)
	}
	if got := ExtractSpawnHashA(data[:80])[42]; got != 0x2D1E3A9A {
		t.Fatalf("complete raw hashA at EOF: got %x", got)
	}
	if got := ExtractSpawnHashA(data[:79]); len(got) != 0 {
		t.Fatalf("incomplete raw hashA: got %v", got)
	}
	data = spawnFixture(42, 0x45324600, 0, 0)
	if got := ExtractSpawnGadgetHashes(data[:76], nil)[42]; got != "Alibi Prisma" {
		t.Fatalf("complete hashC at EOF: got %q", got)
	}
	data = spawnFixture(42, 0, 0x1CA56E9A, 0x2D1DAE35)
	if got := ExtractSpawnGadgetHashes(data[:83], nil); len(got) != 0 {
		t.Fatalf("incomplete pair: got %v", got)
	}
}

func TestSpawnRequiresArchetypeAndNonzeroEntity(t *testing.T) {
	for _, hashes := range [][3]uint32{
		{0, 0x2D1E3A9A, 0},
		{0x45324600, 0, 0},
		{0, 0x1CA56E9A, 0x2D1DAE35},
	} {
		data := spawnFixture(0, hashes[0], hashes[1], hashes[2])
		if len(ExtractSpawnGadgetHashes(data, nil)) != 0 || len(ExtractSpawnHashA(data)) != 0 {
			t.Fatal("zero entity must be ignored")
		}
		data = spawnFixture(42, hashes[0], hashes[1], hashes[2])
		data[16] = 0
		if len(ExtractSpawnGadgetHashes(data, nil)) != 0 || len(ExtractSpawnHashA(data)) != 0 {
			t.Fatal("hash without SPAWN archetype must be ignored")
		}
	}
}

func TestSpawnZeroEntityAndTruncation(t *testing.T) {
	data := spawnFixture(0, 0, 0x2D1E3A9A, 0)
	if len(ExtractSpawnGadgetHashes(data, nil)) != 0 {
		t.Fatal("zero entity must be ignored")
	}
	data = spawnFixture(42, 0, 0x1CA56E9A, 0x2D1DAE35)
	for n := 0; n < len(data); n++ {
		ExtractSpawnGadgetHashes(data[:n], nil)
		ExtractSpawnHashA(data[:n])
	}
	if got := ExtractSpawnHashA(data)[42]; got != 0x1CA56E9A {
		t.Fatalf("raw hash %x", got)
	}
}
