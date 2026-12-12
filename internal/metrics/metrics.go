package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	OutcomeOK    = "ok"
	OutcomeError = "error"

	// ResultHit and ResultMiss label schedule_cache_requests_total.
	ResultHit  = "hit"
	ResultMiss = "miss"
)

// Collectors are process-wide on the default registry, following the same
// "initialise once, call via package functions" rule as the logger.
var (
	requestsTotal = promauto.NewCounter(prometheus.CounterOpts{Name: "knubaschedulebot_requests_total"})
	deniedTotal   = promauto.NewCounter(prometheus.CounterOpts{Name: "knubaschedulebot_denied_total"})
	errorsTotal   = promauto.NewCounter(prometheus.CounterOpts{Name: "knubaschedulebot_errors_total"})

	updatesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "bot_updates_total",
	}, []string{"handler", "outcome"})
	updateDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "bot_update_duration_seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"handler"})

	cacheRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "schedule_cache_requests_total",
	}, []string{"result"})
	fetchTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "schedule_fetch_total",
	}, []string{"outcome"})
	fetchDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "schedule_fetch_duration_seconds",
		Buckets: prometheus.DefBuckets,
	})
)

// IncRequest records an update handled for an allowed user.
func IncRequest() { requestsTotal.Inc() }

// IncDenied records an update from a user who is not on the allow list.
func IncDenied() { deniedTotal.Inc() }

// IncCacheHit records a schedule site response served from Redis.
func IncCacheHit() { cacheRequests.WithLabelValues(ResultHit).Inc() }

// IncCacheMiss records a request that had to go to the schedule site.
func IncCacheMiss() { cacheRequests.WithLabelValues(ResultMiss).Inc() }

// IncErrors records an error-level event. Called by the logging hook, not
// directly.
func IncErrors() { errorsTotal.Inc() }

// ObserveUpdate records one handled Telegram update.
func ObserveUpdate(handler string, start time.Time, failed bool) {
	updatesTotal.WithLabelValues(handler, outcome(failed)).Inc()
	updateDuration.WithLabelValues(handler).Observe(time.Since(start).Seconds())
}

// ObserveFetch records one call to the schedule site.
func ObserveFetch(start time.Time, err error) {
	fetchTotal.WithLabelValues(outcome(err != nil)).Inc()
	fetchDuration.Observe(time.Since(start).Seconds())
}

// Handler renders every registered collector in Prometheus text format.
func Handler() http.Handler { return promhttp.Handler() }

func outcome(failed bool) string {
	if failed {
		return OutcomeError
	}

	return OutcomeOK
}
