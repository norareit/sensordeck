package cli

import (
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/norareit/sensordeck/internal/config"
)

// readingsStart is the start of a round in the tests of the document, in another zone than UTC.
var readingsStart = time.Date(2026, 11, 30, 15, 3, 7, 120_000_000, time.FixedZone("CET", 3600))

func above(threshold int16) config.Threshold {
	return config.Threshold{Above: threshold, HasAbove: true}
}

func below(threshold int16) config.Threshold {
	return config.Threshold{Below: threshold, HasBelow: true}
}

// documentOf gives the document of the settings, with an interval of one second, and the readings.
func documentOf(settings config.Config, readings map[string]float64) readingsDocument {
	if settings.Interval == 0 {
		settings.Interval = time.Second
	}
	return newReadingsDocument(settings, readings, readingsStart)
}

func valueOf(test *testing.T, document readingsDocument, name string) metricReading {
	test.Helper()
	member, found := document.Metrics[name]
	if !found {
		test.Fatalf("no member %s in %+v", name, document.Metrics)
	}
	return member
}

func TestReadingsDocumentHoldsEveryMappedMetricWithItsValueAndUnit(test *testing.T) {
	settings := config.Config{Mappings: []config.Mapping{{Name: "cpu.temp", Tag: 1}, {Name: "cpu.clock", Tag: 2}, {Name: "gpu.temp", Tag: 3}}}
	document := documentOf(settings, map[string]float64{"cpu.temp": 63.75, "cpu.clock": 1234.4})
	if document.Version != 1 || document.Time != "2026-11-30T14:03:07.120Z" || document.IntervalMS != 1000 {
		test.Errorf("got version %d, time %q, interval %d", document.Version, document.Time, document.IntervalMS)
	}
	if len(document.Metrics) != 3 {
		test.Errorf("got %d members, want 3: %+v", len(document.Metrics), document.Metrics)
	}
	if member := valueOf(test, document, "cpu.temp"); member.Value == nil || *member.Value != 63.75 || member.Unit != "°C" {
		test.Errorf("cpu.temp: %+v", member)
	}
	if member := valueOf(test, document, "cpu.clock"); member.Value == nil || *member.Value != 1234.4 || member.Unit != "MHz" {
		test.Errorf("cpu.clock: %+v", member)
	}
	if member := valueOf(test, document, "gpu.temp"); member.Value != nil || member.Unit != "°C" || member.Alarm {
		test.Errorf("gpu.temp: %+v", member)
	}
	settings.Interval = 250 * time.Millisecond
	if document := newReadingsDocument(settings, nil, readingsStart); document.IntervalMS != 250 {
		test.Errorf("interval of 250ms gives %d", document.IntervalMS)
	}
}

func TestReadingsDocumentGivesNoValueForAReadingThatIsNotFinite(test *testing.T) {
	settings := config.Config{
		Mappings: []config.Mapping{{Name: "cpu.temp", Tag: 1}},
		Alarms:   []config.AlarmPair{{Name: "gpu.temp", Threshold: above(85), Normal: 2, Alarm: 3}},
	}
	document := documentOf(settings, map[string]float64{"cpu.temp": math.NaN(), "gpu.temp": math.Inf(1)})
	for _, name := range []string{"cpu.temp", "gpu.temp"} {
		if member := valueOf(test, document, name); member.Value != nil || member.Alarm {
			test.Errorf("%s: %+v", name, member)
		}
	}
}

func TestReadingsDocumentGivesTheUnitOfACustomMetric(test *testing.T) {
	settings := config.Config{
		Mappings: []config.Mapping{{Name: "pump.speed", Tag: 1}, {Name: "fan.level", Tag: 2}},
		Metrics:  []config.Metric{{Name: "pump.speed", Unit: "rpm"}, {Name: "fan.level"}},
	}
	document := documentOf(settings, map[string]float64{"pump.speed": 1800})
	if member := valueOf(test, document, "pump.speed"); member.Unit != "rpm" {
		test.Errorf("pump.speed: %+v", member)
	}
	if member := valueOf(test, document, "fan.level"); member.Unit != "" {
		test.Errorf("fan.level: %+v", member)
	}
}

func intPointer(value int16) *int16 { return &value }

func TestReadingsDocumentGivesTheThresholdsOfEachPairInTheOrderOfTheNormalTags(test *testing.T) {
	both := config.Threshold{Above: 90, Below: 5, HasAbove: true, HasBelow: true}
	settings := config.Config{
		Mappings: []config.Mapping{{Name: "cpu.util", Tag: 1}},
		Alarms: []config.AlarmPair{
			{Name: "gpu.temp", Threshold: above(85), Normal: 2, Alarm: 3},
			{Name: "cpu.temp", Threshold: below(10), Normal: 4, Alarm: 5},
			{Name: "nvme.1.temp", Threshold: both, Normal: 6, Alarm: 7},
			{Name: "ram.util", Threshold: below(20), Normal: 8, Alarm: 9},
			{Name: "ram.util", Threshold: above(80), Normal: 10, Alarm: 11},
		},
	}
	document := documentOf(settings, nil)
	cases := map[string][]readingThreshold{
		"cpu.util":    {},
		"gpu.temp":    {{Above: intPointer(85)}},
		"cpu.temp":    {{Below: intPointer(10)}},
		"nvme.1.temp": {{Above: intPointer(90), Below: intPointer(5)}},
		"ram.util":    {{Below: intPointer(20)}, {Above: intPointer(80)}},
	}
	for name, want := range cases {
		member := valueOf(test, document, name)
		if member.Thresholds == nil || !reflect.DeepEqual(member.Thresholds, want) {
			test.Errorf("%s: thresholds %+v, want %+v", name, member.Thresholds, want)
		}
	}
}

func TestReadingsDocumentJudgesTheAlarmOnTheValueSentToTheScreen(test *testing.T) {
	cases := []struct {
		name    string
		pairs   []config.Threshold
		reading float64
		want    bool
	}{
		{"equal to above", []config.Threshold{above(85)}, 85, false},
		{"rounds past above", []config.Threshold{above(85)}, 85.5, true},
		{"rounds to above", []config.Threshold{above(85)}, 85.4, false},
		{"rounds past below", []config.Threshold{below(10)}, 9.4, true},
		{"rounds to below", []config.Threshold{below(10)}, 9.5, false},
		{"only the second pair", []config.Threshold{above(90), below(50)}, 40, true},
	}
	for _, each := range cases {
		var pairs []config.AlarmPair
		for index, threshold := range each.pairs {
			pairs = append(pairs, config.AlarmPair{Name: "gpu.temp", Threshold: threshold, Normal: uint8(2*index + 1), Alarm: uint8(2*index + 2)})
		}
		document := documentOf(config.Config{Alarms: pairs}, map[string]float64{"gpu.temp": each.reading})
		if member := valueOf(test, document, "gpu.temp"); member.Alarm != each.want {
			test.Errorf("%s: alarm %v, want %v", each.name, member.Alarm, each.want)
		}
	}
}

func TestReadingsDocumentMarshalsToTheFormatOfTheFile(test *testing.T) {
	settings := config.Config{Mappings: []config.Mapping{{Name: "gpu.temp", Tag: 1}}}
	data, err := json.Marshal(documentOf(settings, nil))
	if err != nil {
		test.Fatal(err)
	}
	want := `{"version":1,"time":"2026-11-30T14:03:07.120Z","interval_ms":1000,"metrics":{"gpu.temp":{"value":null,"unit":"°C","thresholds":[],"alarm":false}}}`
	if string(data) != want {
		test.Errorf("got %s, want %s", data, want)
	}
	settings = config.Config{Alarms: []config.AlarmPair{{Name: "gpu.temp", Threshold: above(85), Normal: 1, Alarm: 2}}}
	data, err = json.Marshal(documentOf(settings, map[string]float64{"gpu.temp": 86}))
	if err != nil {
		test.Fatal(err)
	}
	want = `{"version":1,"time":"2026-11-30T14:03:07.120Z","interval_ms":1000,"metrics":{"gpu.temp":{"value":86,"unit":"°C","thresholds":[{"above":85}],"alarm":true}}}`
	if string(data) != want {
		test.Errorf("got %s, want %s", data, want)
	}
}

func TestReadingsDocumentOfTheProbesThemeHoldsItsTwelveMetrics(test *testing.T) {
	loaded, err := newSession(test).loadConfig("/c/config.yaml", []byte("theme: minimal-dark-probes\n"))
	if err != nil {
		test.Fatal(err)
	}
	document := documentOf(loaded.settings, nil)
	names := make([]string, 0, len(document.Metrics))
	for name := range document.Metrics {
		names = append(names, name)
	}
	slices.Sort(names)
	want := []string{"commander.1.temp", "commander.2.temp", "cpu.temp", "cpu.util", "gpu.mem.used", "gpu.temp", "gpu.util",
		"net.down", "net.up", "nvme.2.temp", "ram.used", "ram.util"}
	if !slices.Equal(names, want) {
		test.Errorf("members %v, want %v", names, want)
	}
	thresholds := map[string]int16{"cpu.temp": 90, "gpu.temp": 85, "nvme.2.temp": 70, "commander.1.temp": 60, "commander.2.temp": 35}
	for _, name := range want {
		got := document.Metrics[name].Thresholds
		threshold, alarmed := thresholds[name]
		wanted := []readingThreshold{}
		if alarmed {
			wanted = []readingThreshold{{Above: intPointer(threshold)}}
		}
		if !reflect.DeepEqual(got, wanted) {
			test.Errorf("%s: thresholds %+v, want %+v", name, got, wanted)
		}
	}
}
