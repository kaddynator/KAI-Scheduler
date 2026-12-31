// Copyright 2025 NVIDIA CORPORATION
// SPDX-License-Identifier: Apache-2.0

package queue_order

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	rs "github.com/kai-scheduler/KAI-scheduler/pkg/scheduler/plugins/proportion/resource_share"
)

func idleQueue(name string, cpu, memory, gpu float64, created int64) *rs.QueueAttributes {
	share := func(v float64) rs.ResourceShare {
		return rs.ResourceShare{Deserved: v, FairShare: v, MaxAllowed: -1}
	}
	return &rs.QueueAttributes{
		Name:               name,
		CreationTimestamp:  metav1.NewTime(time.Unix(created, 0)),
		QueueResourceShare: rs.QueueResourceShare{CPU: share(cpu), Memory: share(memory), GPU: share(gpu)},
	}
}

// Idle queues whose allocatable shares are incomparable (one is larger in memory, the other in cpu/gpu)
// fall through prioritizeBasedOnAllocatableShare to the creation-time tie-break. Mixed with a queue that
// dominates one of them, the order becomes cyclic (A < B < C < A), so it is not a valid strict ordering.
func TestGetQueueOrderResultIsTransitiveForIdleQueues(t *testing.T) {
	a := idleQueue("a", 1, 1, 1, 3)
	b := idleQueue("b", 2, 2, 2, 1)
	c := idleQueue("c", 0.5, 5, 0.5, 2)
	total := rs.ResourceQuantities{rs.CpuResource: 100, rs.MemoryResource: 100, rs.GpuResource: 100}
	less := func(l, r *rs.QueueAttributes) bool {
		return GetQueueOrderResult(l, r, nil, nil, nil, nil, nil, nil, total, nil, false) < 0
	}

	assert.False(t, less(a, b) && less(b, c) && less(c, a), "a < b < c < a is a cycle")
}
