package mysql

import "testing"

func TestReadThrottleMetricCachesPerCluster(t *testing.T) {
	probe := &Probe{
		Key:         InstanceKey{Hostname: t.Name(), Port: DefaultMySQLPort},
		MetricQuery: "select 1",
		CacheMillis: 60000,
	}
	// Seed both results before reading so no live MySQL connection is needed.
	values := map[string]float64{"east": 3, "west": 7}
	for cluster, value := range values {
		cacheMySQLThrottleMetric(probe, &MySQLThrottleMetric{
			ClusterName: cluster,
			Key:         probe.Key,
			Value:       value,
		})
	}

	for cluster, want := range values {
		got := ReadThrottleMetric(probe, cluster)
		if got.GetClusterInstanceKey() != GetClusterInstanceKey(cluster, &probe.Key) || got.Value != want || got.Err != nil {
			t.Errorf("ReadThrottleMetric(%q) = %+v, want value %v for that cluster", cluster, got, want)
		}
	}
}
