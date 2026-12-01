// InventorySummary holds the aggregated metrics for the store.
type InventorySummary struct {
	TotalItems int
	TotalUnits int
	TotalValue float64
}

type itemStat struct {
	units int
	value float64
}

// GetSummary uses goroutines and a channel to calculate inventory totals concurrently.
func GetSummary() InventorySummary {
	summary := InventorySummary{
		TotalItems: len(inventory),
	}

	if len(inventory) == 0 {
		return summary
	}

	statsCh := make(chan itemStat, len(inventory))

	// Launch a goroutine per item to compute its subtotal
	for _, item := range inventory {
		go func(it Item) {
			statsCh <- itemStat{
				units: it.Quantity,
				value: float64(it.Quantity) * it.Price,
			}
		}(item)
	}

	// Collect all results from the channel
	for i := 0; i < len(inventory); i++ {
		stat := <-statsCh
		summary.TotalUnits += stat.units
		summary.TotalValue += stat.value
	}
	close(statsCh)

	return summary
}