// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package order

import "testing"

func TestOrderSourceComposeId(t *testing.T) {
	l, _ := orderSourceComposeId("1234")
	expected := int64(825373492)
	if l != expected {
		t.Fatalf(`orderSourceComposeId should be "%d". But it equals "%d"`, expected, l)
	}
	if !orderSourceCheck("a") {
		t.Fatalf(`Not char`)
	}
}

func TestGetOrder(t *testing.T) {
	value, err := ValueOfIdentifier(1)
	if err != nil {
		t.Fatalf(`Get Source with error "%v".`, err)
	}
	constV := CompsoiteBid()

	if constV != value {
		t.Fatalf(`Value %v doesn't equal "%v".`, constV, value)
	}

	valueByName, err := ValueOfName("COMPOSITE_BID")
	if err != nil {
		t.Fatalf(`Get Source with error "%v".`, err)
	}

	if *constV.Name() != *valueByName.Name() {
		t.Fatalf(`Value %v doesn't equal "%v".`, constV, value)
	}
}

// javaOrderSources are the predefined order sources of the Java API of QDS 3.360 (OrderSource): the name, the ID and
// the flags (1 Order, 2 AnalyticOrder, 4 OtcMarketsOrder, 8 SpreadOrder publishable, 16 full order book).
var javaOrderSources = []struct {
	name  string
	id    int64
	flags int64
}{
	{"COMPOSITE_BID", 1, 0},
	{"COMPOSITE_ASK", 2, 0},
	{"REGIONAL_BID", 3, 0},
	{"REGIONAL_ASK", 4, 0},
	{"AGGREGATE_BID", 5, 0},
	{"AGGREGATE_ASK", 6, 0},
	{"COMPOSITE", 7, 0},
	{"REGIONAL", 8, 0},
	{"AGGREGATE", 9, 0},
	{"DEFAULT", 0, 31},
	{"NTV", 5133398, 17},
	{"ntv", 7238774, 1},
	{"NFX", 5129816, 1},
	{"ESPD", 1163087940, 1},
	{"XNFI", 1481524809, 1},
	{"ICE", 4801349, 1},
	{"ISE", 4805445, 9},
	{"DEA", 4474177, 1},
	{"DEX", 4474200, 1},
	{"dex", 6579576, 1},
	{"BYX", 4348248, 1},
	{"BZX", 4348504, 1},
	{"bzx", 6453880, 1},
	{"BATE", 1111577669, 1},
	{"CHIX", 1128810840, 1},
	{"CEUX", 1128617304, 1},
	{"BXTR", 1113085010, 1},
	{"IST", 4805460, 1},
	{"BI20", 1112093232, 1},
	{"ABE", 4276805, 1},
	{"FAIR", 1178683730, 1},
	{"GLBX", 1196180056, 3},
	{"glbx", 1735156344, 1},
	{"ERIS", 1163020627, 1},
	{"XEUR", 1480938834, 1},
	{"xeur", 2019915122, 1},
	{"CFE", 4408901, 1},
	{"C2OX", 1127370584, 1},
	{"SMFE", 1397573189, 1},
	{"smfe", 1936549477, 1},
	{"iex", 6907256, 1},
	{"MEMX", 1296387416, 1},
	{"memx", 1835363704, 1},
	{"OCEA", 1329808705, 1},
	{"ocea", 1868784993, 1},
	{"pink", 1885957739, 5},
	{"ARCA", 1095910209, 1},
	{"arca", 1634886497, 1},
	{"CEDX", 1128612952, 1},
	{"cedx", 1667589240, 1},
	{"IGC", 4802371, 1},
	{"igc", 6907747, 1},
	{"EDX", 4539480, 1},
	{"edx", 6644856, 1},
	{"NUAM", 1314210125, 17},
	{"nuam", 1853186413, 1},
	{"MOON", 1297043278, 1},
	{"moon", 1836019566, 1},
	{"OTCM", 1330922317, 1},
	{"otcm", 1869898605, 1},
	{"BOSS", 1112494931, 1},
	{"boss", 1651471219, 1},
	{"NEO", 5129551, 1},
	{"neo", 7234927, 1},
	{"TSX", 5526360, 17},
	{"tsx", 7631736, 1},
	{"TSXV", 1414748246, 17},
	{"tsxv", 1953724534, 1},
}

// TestOrderSourcesMatchJava checks that the Go API predefines exactly the order sources of the Java API, with the same
// IDs and flags, and that ValueOfName and ValueOfIdentifier return them.
func TestOrderSourcesMatchJava(t *testing.T) {
	count := 0
	sourcesByName.Range(func(_, _ any) bool { count++; return true })
	if count != len(javaOrderSources) {
		t.Errorf("%d predefined order sources, the Java API has %d", count, len(javaOrderSources))
	}
	for _, java := range javaOrderSources {
		byName, err := ValueOfName(java.name)
		if err != nil || !byName.isBuiltin {
			t.Errorf("%s is not predefined (%v)", java.name, err)
			continue
		}
		if byName.Id() != java.id || byName.pubFlags != java.flags {
			t.Errorf("%s: id %d, flags %d; the Java API has id %d, flags %d", java.name, byName.Id(),
				byName.pubFlags, java.id, java.flags)
		}
		if byId, err := ValueOfIdentifier(java.id); err != nil || byId != byName {
			t.Errorf("ValueOfIdentifier(%d) = %v, %v; want %s", java.id, byId, err, java.name)
		}
	}
}

// TestIsSpecialSourceId checks the special (synthetic) source IDs against the Java API: 1 to 9.
func TestIsSpecialSourceId(t *testing.T) {
	for id := int64(0); id <= 12; id++ {
		if got, want := IsSpecialSourceId(id), id >= 1 && id <= 9; got != want {
			t.Errorf("IsSpecialSourceId(%d) = %v, want %v", id, got, want)
		}
	}
}

// TestUnitaryOrderSources checks the accessors of the unitary sources.
func TestUnitaryOrderSources(t *testing.T) {
	for want, source := range map[string]*Source{"COMPOSITE": Composite(), "REGIONAL": Regional(), "AGGREGATE": Aggregate()} {
		if *source.Name() != want {
			t.Errorf("%s accessor returns %s", want, *source.Name())
		}
	}
}
