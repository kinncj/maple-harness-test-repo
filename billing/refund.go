package billing

// Refund is what goes back, in cents.
func Refund(priceCents, percent int) int { return priceCents * percent / 100 }
