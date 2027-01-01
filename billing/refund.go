package billing

// Refund is what goes back, in cents, rounded half up.
func Refund(priceCents, percent int) int { return (priceCents*percent + 50) / 100 }
