package payment

import "fmt"

// PaymentStrategy Interface (equivalent to Java interface)
type PaymentStrategy interface {
	ProcessPayment(amount float64)
}

// -------------------- Concrete Strategies --------------------

// CashPayment Strategy
type CashPayment struct{}

func NewCashPayment() *CashPayment {
	return &CashPayment{}
}

func (c *CashPayment) ProcessPayment(amount float64) {
	fmt.Printf("Processing cash payment of ₹%.2f\n", amount)
}

// CreditCardPayment Strategy
type CreditCardPayment struct{}

func NewCreditCardPayment() *CreditCardPayment {
	return &CreditCardPayment{}
}

func (cc *CreditCardPayment) ProcessPayment(amount float64) {
	fmt.Printf("Processing credit card payment of ₹%.2f\n", amount)
}

// -------------------- Client Class --------------------

type Payment struct {
	Amount          float64
	PaymentStrategy PaymentStrategy
}

func NewPayment(amount float64, strategy PaymentStrategy) *Payment {
	return &Payment{
		Amount:          amount,
		PaymentStrategy: strategy,
	}
}

func GetPaymentStrategy(choice int) PaymentStrategy {
	switch choice {
	case 1:
		return NewCreditCardPayment()
	case 2:
		return NewCashPayment()
	default:
		fmt.Println("Invalid choice! Defaulting to Credit Card payment.")
		return NewCreditCardPayment()
	}
}

func (p *Payment) ProcessPayment() {
	if p.Amount > 0 {
		p.PaymentStrategy.ProcessPayment(p.Amount)
	} else {
		fmt.Println("Invalid payment amount")
	}
}
