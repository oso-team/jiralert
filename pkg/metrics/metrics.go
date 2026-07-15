// Copyright 2026 The JIRAlert Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package metrics

import (
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	webhooksTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "jiralert_webhooks_total",
			Help: "Alertmanager webhooks processed by JIRAlert, classified by receiver and outcome.",
		},
		[]string{"receiver", "outcome"},
	)
	jiraOperationsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "jiralert_jira_operations_total",
			Help: "Jira API operations performed by JIRAlert, classified by receiver, operation, outcome, and HTTP status code.",
		},
		[]string{"receiver", "operation", "outcome", "status_code"},
	)
)

func init() {
	prometheus.MustRegister(webhooksTotal)
	prometheus.MustRegister(jiraOperationsTotal)
}

// ObserveWebhook records the final outcome of one Alertmanager webhook.
func ObserveWebhook(receiver, outcome string) {
	webhooksTotal.WithLabelValues(receiver, outcome).Inc()
}

// ObserveJiraOperation records one Jira API call. Callers must use a bounded
// operation and outcome value and pass zero when no HTTP response was received.
func ObserveJiraOperation(receiver, operation, outcome string, statusCode int) {
	jiraOperationsTotal.WithLabelValues(receiver, operation, outcome, strconv.Itoa(statusCode)).Inc()
}
