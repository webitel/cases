package postgres

import (
	"testing"

	"github.com/webitel/webitel-go-kit/pkg/sqlkit/order"
)

type orderMd struct {
	name  string
	order *order.Sorter
}

func allOrders() []orderMd {
	return []orderMd{
		{name: "caseCommentOrder", order: caseCommentOrder},
		{name: "caseFileOrder", order: caseFileOrder},
		{name: "caseLinkOrder", order: caseLinkOrder},
		{name: "closeReasonGroupOrder", order: closeReasonGroupOrder},
		{name: "closeReasonOrder", order: closeReasonOrder},
		{name: "priorityOrder", order: priorityOrder},
		{name: "slaConditionOrder", order: slaConditionOrder},
		{name: "slaOrder", order: slaOrder},
		{name: "sourceOrder", order: sourceOrder},
		{name: "statusConditionOrder", order: statusConditionOrder},
		{name: "statusOrder", order: statusOrder},
	}
}

func TestDefaultOrders(t *testing.T) {
	t.Parallel()

	for _, tt := range allOrders() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := tt.order.Resolve(nil); err != nil {
				t.Errorf("DefaultOrder got error: %v", err)
			}
		})
	}
}
