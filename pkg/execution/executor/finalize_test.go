package executor

import (
	"testing"

	"github.com/inngest/inngest/pkg/consts"
	"github.com/stretchr/testify/require"
)

func TestFinalizationStackAttributes(t *testing.T) {
	attrs := finalizationStackAttributes([]string{"step-a", "step-b"})

	require.Len(t, attrs, 1)
	require.Equal(t, consts.OtelSysStepStack, string(attrs[0].Key))
	require.Equal(t, "step-a,step-b", attrs[0].Value.AsString())
}

func TestFinalizationStackAttributesEmpty(t *testing.T) {
	require.Empty(t, finalizationStackAttributes(nil))
	require.Empty(t, finalizationStackAttributes([]string{}))
}
