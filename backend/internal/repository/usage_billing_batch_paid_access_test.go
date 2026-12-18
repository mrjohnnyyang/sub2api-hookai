package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUsageBillingBatchBalanceFallsBackBeforeDatabaseAccess(t *testing.T) {
	r := &usageBillingRepository{}
	_, err := r.ApplyBatch(context.Background(), []*service.UsageBillingCommand{{BalanceCost: 1}})
	require.ErrorContains(t, err, "sequential credit deduction")
}
