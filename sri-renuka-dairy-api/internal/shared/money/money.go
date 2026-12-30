package money

import "fmt"

// Amount stores INR values in paise. Never use floating-point values for money.
type Amount int64

func FromPaise(paise int64) Amount {
	return Amount(paise)
}

func FromRupeesPaise(rupees int64, paise int64) (Amount, error) {
	if paise < 0 || paise > 99 {
		return 0, fmt.Errorf("paise must be between 0 and 99")
	}
	if rupees < 0 {
		return 0, fmt.Errorf("rupees must not be negative")
	}
	return Amount(rupees*100 + paise), nil
}

func (a Amount) Paise() int64 {
	return int64(a)
}

func (a Amount) Add(other Amount) Amount {
	return a + other
}

func (a Amount) Sub(other Amount) Amount {
	return a - other
}

func (a Amount) IsNegative() bool {
	return a < 0
}
