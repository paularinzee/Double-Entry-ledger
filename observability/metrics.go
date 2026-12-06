package observability

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	ledgerTransactions = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "ledger_transactions_total",
		Help: "Total number of ledger transactions processed.",
	}, []string{"operation"})
	ledgerTransactionFailures = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "ledger_transaction_failures_total",
		Help: "Total number of ledger transactions that failed.",
	}, []string{"operation"})
	ledgerTransactionDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "ledger_transaction_duration_seconds",
		Help:    "End-to-end duration of ledger transactions, including retries.",
		Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
	}, []string{"operation"})
)

func init() {
	prometheus.MustRegister(ledgerTransactions, ledgerTransactionFailures, ledgerTransactionDuration)
}

func RecordLedgerTransaction(operation string, duration time.Duration, failed bool) {
	ledgerTransactions.WithLabelValues(operation).Inc()
	ledgerTransactionDuration.WithLabelValues(operation).Observe(duration.Seconds())
	if failed {
		ledgerTransactionFailures.WithLabelValues(operation).Inc()
	}
}
