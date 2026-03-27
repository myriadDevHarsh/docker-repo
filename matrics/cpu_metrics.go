package metrics

import (
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/shirou/gopsutil/v3/process"
)

// Gauge because CPU usage rises and falls.
var ProcessCPUUsagePercent = prometheus.NewGauge(prometheus.GaugeOpts{
	Namespace: "myapp",
	Subsystem: "process",
	Name:      "cpu_usage_percent",
	Help:      "Current CPU utilisation percentage of the process",
})

// Run forever in the background, refreshing the gauge on a timer.
func RunCPUMetrics(interval time.Duration) {
	proc, err := process.NewProcess(int32(os.Getpid()))
	if err != nil {
		panic("metrics: cannot create process handle: " + err.Error())
	}
	go func() {
		for {
			if pct, err := proc.Percent(0); err == nil {
				ProcessCPUUsagePercent.Set(pct)
			}
			time.Sleep(interval)
		}
	}()
}
