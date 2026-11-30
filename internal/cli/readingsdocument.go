package cli

import (
	"math"
	"slices"
	"time"

	"github.com/norareit/sensordeck/internal/config"
	"github.com/norareit/sensordeck/internal/sensors"
)

// readingsDocument is what the readings file holds after a round, in the form encoding/json writes.
type readingsDocument struct {
	Version    int                      `json:"version"`
	Time       string                   `json:"time"`
	IntervalMS int64                    `json:"interval_ms"`
	Metrics    map[string]metricReading `json:"metrics"`
}

// metricReading is a mapped metric in the readings file. Value is nil when the round has no finite reading of it.
type metricReading struct {
	Value      *float64           `json:"value"`
	Unit       string             `json:"unit"`
	Thresholds []readingThreshold `json:"thresholds"`
	Alarm      bool               `json:"alarm"`
}

// readingThreshold is the threshold of an alarm pair, with the members the pair has.
type readingThreshold struct {
	Above *int16 `json:"above,omitempty"`
	Below *int16 `json:"below,omitempty"`
}

// readingsVersion is raised by a change that removes a member, renames one or changes what one means, and not by one
// that adds a member.
const readingsVersion = 1

// newReadingsDocument gives the document of a round that started at start, with a member for each mapped metric of the
// settings, read or not.
func newReadingsDocument(settings config.Config, readings map[string]float64, start time.Time) readingsDocument {
	metrics := make(map[string]metricReading)
	for _, name := range settings.MetricNames() {
		metrics[name] = newMetricReading(settings, name, readings)
	}
	return readingsDocument{
		Version:    readingsVersion,
		Time:       start.UTC().Format("2006-01-02T15:04:05.000Z"),
		IntervalMS: settings.Interval.Milliseconds(),
		Metrics:    metrics,
	}
}

func newMetricReading(settings config.Config, name string, readings map[string]float64) metricReading {
	member := metricReading{Unit: unitOfMetric(settings, name), Thresholds: []readingThreshold{}}
	reading, found := readings[name]
	if found && !math.IsNaN(reading) && !math.IsInf(reading, 0) {
		member.Value = &reading
	}
	for _, pair := range settings.Alarms {
		if pair.Name != name {
			continue
		}
		member.Thresholds = append(member.Thresholds, thresholdOf(pair.Threshold))
		// The rule of roundUnits, so that the file and the screen agree at the edge.
		if member.Value != nil && pair.Threshold.Alarm(sensors.ToValue(*member.Value)) {
			member.Alarm = true
		}
	}
	return member
}

// unitOfMetric gives the key unit of a custom metric and the unit of the table of metrics for a built-in one.
func unitOfMetric(settings config.Config, name string) string {
	if index := slices.IndexFunc(settings.Metrics, func(each config.Metric) bool { return each.Name == name }); index >= 0 {
		return settings.Metrics[index].Unit
	}
	return sensors.Unit(name)
}

func thresholdOf(threshold config.Threshold) readingThreshold {
	var result readingThreshold
	if threshold.HasAbove {
		result.Above = &threshold.Above
	}
	if threshold.HasBelow {
		result.Below = &threshold.Below
	}
	return result
}
