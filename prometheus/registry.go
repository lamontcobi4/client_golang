package prometheus

import (
	"sync"
	"github.com/prometheus/client_model/go"
)

// Registry is a thread-safe registry of collectors.
type Registry struct {
	mtx        sync.RWMutex
	collectors map[uint64]Collector
}

// Gather collects all metrics from the registry.
func (r *Registry) Gather() ([]*dto.MetricFamily, error) {
	r.mtx.RLock()
	// Snapshot the collectors to ensure consistency during gathering
	collectors := make([]Collector, 0, len(r.collectors))
	for _, c := range r.collectors {
		collectors = append(collectors, c)
	}
	r.mtx.RUnlock()

	// Perform collection on the snapshot
	var metricFamilies []*dto.MetricFamily
	for _, c := range collectors {
		// ... collection logic ...
	}
	return metricFamilies, nil
}