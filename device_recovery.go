package core

import "context"

// maxAutomaticDeviceProfileResets is deliberately one per public read operation.
// The upstream SDK defaults to two; Core keeps its automatic recovery one-shot
// and charges registration, re-activation and the complete retry to one budget.
const maxAutomaticDeviceProfileResets = 1

type deviceRecoveryOperationKey struct{}

// withDeviceRecoveryOperationBudget applies one generation-aware anonymous
// profile replacement to a complete public read operation after the upstream
// explicitly rejects the device or installation identity.
func (c *Client) withDeviceRecoveryOperationBudget(ctx context.Context, operation func(context.Context) error) error {
	if c == nil {
		return newCoreError(CodeInvalidArgument, "client.operation", nil)
	}
	return c.withDeviceRecoveryOperationBudgetLimit(ctx, "client.operation", c.requestBudgetLimit, operation)
}

// withDeviceRecoveryOperationBudgetLimit is the operation-budget-preserving
// variant for APIs that have their own documented request cap. Nested Core
// operations inherit both the marker and the same request budget, so they do
// not create nested recovery loops or silently reset the budget.
func (c *Client) withDeviceRecoveryOperationBudgetLimit(
	ctx context.Context,
	op string,
	limit int,
	operation func(context.Context) error,
) error {
	if c == nil {
		return newCoreError(CodeInvalidArgument, op, nil)
	}
	if ctx != nil {
		if _, recovering := ctx.Value(deviceRecoveryOperationKey{}).(bool); recovering {
			return c.withOperationBudgetLimit(ctx, limit, operation)
		}
	}
	return c.withClientOperation(ctx, op, func(operationCtx context.Context) error {
		if _, exists := operationCtx.Value(requestBudgetKey{}).(*requestBudget); !exists {
			operationCtx = context.WithValue(operationCtx, requestBudgetKey{}, &requestBudget{limit: int64(limit)})
		}
		operationCtx = context.WithValue(operationCtx, deviceRecoveryOperationKey{}, true)
		for resets := 0; ; {
			expectedGeneration := c.playbackProfileGeneration.Load()
			err := operation(operationCtx)
			if ErrorCodeOf(err) != CodeDeviceRejected || resets >= maxAutomaticDeviceProfileResets {
				return err
			}
			resets++
			// A concurrent operation may already have replaced this generation.
			// In that case the staged replacement helper reuses the committed
			// profile and this operation simply retries with that identity.
			if _, _, replaceErr := c.replaceDeviceProfileIfGeneration(operationCtx, expectedGeneration); replaceErr != nil {
				// Never hide the original server rejection if staged registration
				// or atomic persistence fails. The previous profile remains intact.
				return err
			}
		}
	})
}
