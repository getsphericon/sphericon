package httptelemetry

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

// Filter at measurement time so an operator's custom views and exemplars can
// also use the standard instruments without seeing arbitrary destinations.
type privateURLMeterProvider struct{ metric.MeterProvider }

func (p privateURLMeterProvider) Meter(name string, opts ...metric.MeterOption) metric.Meter {
	return privateURLMeter{p.MeterProvider.Meter(name, opts...)}
}

type privateURLMeter struct{ metric.Meter }

func (m privateURLMeter) Float64Histogram(name string, opts ...metric.Float64HistogramOption) (metric.Float64Histogram, error) {
	instrument, err := m.Meter.Float64Histogram(name, opts...)
	return privateURLFloatHistogram{instrument}, err
}

func (m privateURLMeter) Int64Histogram(name string, opts ...metric.Int64HistogramOption) (metric.Int64Histogram, error) {
	instrument, err := m.Meter.Int64Histogram(name, opts...)
	return privateURLIntHistogram{instrument}, err
}

func (m privateURLMeter) Int64UpDownCounter(name string, opts ...metric.Int64UpDownCounterOption) (metric.Int64UpDownCounter, error) {
	instrument, err := m.Meter.Int64UpDownCounter(name, opts...)
	return privateURLCounter{instrument}, err
}

type privateURLFloatHistogram struct{ metric.Float64Histogram }

func (h privateURLFloatHistogram) Record(ctx context.Context, value float64, opts ...metric.RecordOption) {
	attrs := metric.NewRecordConfig(opts).Attributes()
	h.Float64Histogram.Record(ctx, value, withoutDestination(attrs))
}

type privateURLIntHistogram struct{ metric.Int64Histogram }

func (h privateURLIntHistogram) Record(ctx context.Context, value int64, opts ...metric.RecordOption) {
	attrs := metric.NewRecordConfig(opts).Attributes()
	h.Int64Histogram.Record(ctx, value, withoutDestination(attrs))
}

type privateURLCounter struct{ metric.Int64UpDownCounter }

func (c privateURLCounter) Add(ctx context.Context, value int64, opts ...metric.AddOption) {
	attrs := metric.NewAddConfig(opts).Attributes()
	c.Int64UpDownCounter.Add(ctx, value, withoutDestination(attrs))
}

func withoutDestination(attrs attribute.Set) metric.MeasurementOption {
	filtered, _ := attrs.Filter(func(kv attribute.KeyValue) bool {
		return kv.Key != semconv.ServerAddressKey && kv.Key != semconv.ServerPortKey
	})
	return metric.WithAttributeSet(filtered)
}
