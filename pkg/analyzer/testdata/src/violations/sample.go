package violations

type Order struct {
	ID         string
	CustomerID string
	Subtotal   float64
	TaxRate    float64
	Discount   float64
}

func CalculateShippingBad(order Order) float64 { // want `stamp coupling: 'order' has 5 fields but only 'Subtotal' is read; pass that field directly \(Data Coupling\)`
	if order.Subtotal > 50.0 {
		return 0.0
	}
	return 9.99
}

func CalculateShippingGood(subtotal float64) float64 {
	if subtotal > 50.0 {
		return 0.0
	}
	return 9.99
}

func ApplyDiscountBad(amount float64, isVIP bool) float64 { // want "control coupling: boolean flag 'isVIP' dictates internal branching; consider splitting into two cohesive functions"
	if isVIP {
		return amount * 0.80
	}
	return amount * 0.95
}

func s1() {}
func s2() {}
func s3() {}
func s4() {}
func s5() {}
func s6() {}
func s7() {}
func s8() {}

func OverloadedBad() { // want `high fan-out: OverloadedBad calls 8 unique functions \(Page-Jones recommends <= 7\)`
	s1()
	s2()
	s3()
	s4()
	s5()
	s6()
	s7()
	s8()
}

//ssdlint:dispatcher
func TransactionDispatcherAllowed() {
	s1()
	s2()
	s3()
	s4()
	s5()
	s6()
	s7()
	s8()
}

// Type conversions are not calls to other functions, so this must not be
// reported even though it has more than seven conversions.
func ConversionsOnly(x int) float64 {
	a := float64(x)
	b := float32(x)
	c := int8(x)
	d := int16(x)
	e := int32(x)
	f := int64(x)
	g := uint(x)
	h := uint8(x)
	return a + float64(b) + float64(c) + float64(d) + float64(e) + float64(f) + float64(g) + float64(h)
}

// Conversions must not count towards the limit: seven real calls plus
// several conversions stays within bounds.
func SevenCallsAndConversions(x int) float64 {
	s1()
	s2()
	s3()
	s4()
	s5()
	s6()
	s7()
	return float64(x) + float64(int8(x)) + float64(int16(x))
}

// A directive-style doc comment mixed with ordinary text still exempts it.
// Dispatches to many handlers.
//
//ssdlint:dispatcher
func DocumentedDispatcherAllowed() {
	s1()
	s2()
	s3()
	s4()
	s5()
	s6()
	s7()
	s8()
}
