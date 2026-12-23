package parser

import (
	"encoding/json"
	"io"
	"os"
	"reflect"
	"testing"
)

func TestAppendEntryJSONMatchesStdlib(t *testing.T) {
	e := Entry{
		Time:         142,
		Type:         "DOTA_COMBATLOG_DEATH",
		AttackerName: "npc_dota_hero_pudge",
		TargetName:   "npc_dota_hero_antimage",
		Inflictor:    "pudge_meat_hook",
		AttackerHero: boolPtr(true),
		TargetHero:   boolPtr(true),
		Value:        intPtr(360),
		StunDuration: float32Ptr(1.25),
		Key:          "hello \"world\"\nline2\\slash",
		Tick:         intPtr(12345),
		AssistSlots:  []int{0, 2, 4},
	}
	fastBytes := appendEntryJSON(nil, &e)
	stdBytes, err := json.Marshal(&e)
	if err != nil {
		t.Fatalf("stdlib marshal: %v", err)
	}
	var got, want map[string]any
	if err := json.Unmarshal(fastBytes, &got); err != nil {
		t.Fatalf("unmarshal fast JSON (%s): %v", string(fastBytes), err)
	}
	if err := json.Unmarshal(stdBytes, &want); err != nil {
		t.Fatalf("unmarshal stdlib JSON: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON mismatch:\ngot:  %v\nwant: %v", got, want)
	}
}

func TestCombatLogNamesForUnit(t *testing.T) {
	rp := &ReplayParser{
		combatLogNamesByUnit: make(map[string][2]string),
	}
	cases := []struct {
		unit string
		want [2]string
	}{
		{"CDOTA_Unit_Hero_AntiMage", [2]string{"npc_dota_hero_antimage", "npc_dota_hero_anti_mage"}},
		{"CDOTA_Unit_Hero_Pudge", [2]string{"npc_dota_hero_pudge", "npc_dota_hero_pudge"}},
		{"CDOTA_Unit_Hero_ShadowShaman", [2]string{"npc_dota_hero_shadowshaman", "npc_dota_hero_shadow_shaman"}},
	}
	for _, tc := range cases {
		got := rp.combatLogNamesForUnit(tc.unit)
		if got != tc.want {
			t.Fatalf("combatLogNamesForUnit(%q) = %v, want %v", tc.unit, got, tc.want)
		}
	}
}

func TestDecompressionMagicSniffing(t *testing.T) {
	if !IsZstd([]byte{0x28, 0xB5, 0x2F, 0xFD, 0x00}) {
		t.Fatal("expected zstd magic detection")
	}
	if !IsBzip2([]byte("BZh91AY&SY")) {
		t.Fatal("expected bzip2 magic detection")
	}
	if IsZstd([]byte("PBDEMS2\x00")) || IsBzip2([]byte("PBDEMS2\x00")) {
		t.Fatal("raw Source 2 demo header should not match compressed magics")
	}
}

func BenchmarkParseBuffer(b *testing.B) {
	replay := os.Getenv("BENCH_REPLAY")
	if replay == "" {
		b.Skip("set BENCH_REPLAY=/path/to/match.dem to run replay benchmark")
	}
	data, err := os.ReadFile(replay)
	if err != nil {
		b.Fatalf("read replay: %v", err)
	}
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ParseBytes(data, io.Discard, Options{}); err != nil {
			b.Fatalf("ParseBytes: %v", err)
		}
	}
}

func BenchmarkParseStream(b *testing.B) {
	replay := os.Getenv("BENCH_REPLAY")
	if replay == "" {
		b.Skip("set BENCH_REPLAY=/path/to/match.dem to run replay benchmark")
	}
	fi, err := os.Stat(replay)
	if err != nil {
		b.Fatalf("stat replay: %v", err)
	}
	b.SetBytes(fi.Size())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f, err := os.Open(replay)
		if err != nil {
			b.Fatalf("open replay: %v", err)
		}
		_, err = ParseReader(f, io.Discard, Options{UseBuffer: false})
		_ = f.Close()
		if err != nil {
			b.Fatalf("ParseReader: %v", err)
		}
	}
}
