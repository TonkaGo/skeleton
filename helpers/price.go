package helpers

import "fmt"

// Price formats a cent amount as Swiss francs: {{ price 1290 }} → "CHF 12.90".
func Price(cents int) string {
	if cents < 0 {
		return fmt.Sprintf("-CHF %d.%02d", (-cents)/100, (-cents)%100)
	}
	return fmt.Sprintf("CHF %d.%02d", cents/100, cents%100)
}
