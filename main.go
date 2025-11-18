package main

import (
	"parkinglot2/models"
	"parkinglot2/parkingfarestrategy"
	"parkinglot2/parkinglot"
	parkingspot "parkinglot2/parkinngspot"
	payment "parkinglot2/paymentstrategy"
	"parkinglot2/vehicle"
)

func main() {
	spots := []parkingspot.ParkingSpot{
		parkingspot.NewBikeSpot(1, "Bike"),
		parkingspot.NewCarSpot(2, "Bike"),
		parkingspot.NewBikeSpot(3, "Bike"),
		parkingspot.NewCarSpot(4, "Car"),
	}

	parkingLot := parkinglot.NewParkingLot(spots)

	f1 := parkingfarestrategy.BaseParkingFareStrategy{}
	f2 := parkingfarestrategy.PremimumParkingFareStrategy{}

	Bike1 := vehicle.NewBikeTypeVehicle("Bike", "Bs1y8", f1)
	// Bike2 := vehicle.NewBikeTypeVehicle("Bike", "Bs1y8", f2)

	// car1 := vehicle.NewBikeTypeVehicle("Car", "Bs1y832", f1)
	car2 := vehicle.NewBikeTypeVehicle("Car", "Bs1y812", f2)

	parkingSpot1 := parkingLot.ParkVehicle(Bike1)
	parkingSpot2 := parkingLot.ParkVehicle(car2)

	amount1 := f1.CalcaulateFare("Bike", 3, models.HOURS)
	amount2 := f2.CalcaulateFare("Bike", 2, models.Days)

	pay1 := payment.NewCashPayment()
	pay2 := payment.NewCreditCardPayment()

	pay1.ProcessPayment(amount1)
	parkingLot.VacateSpot(parkingSpot1, Bike1)
	pay2.ProcessPayment(amount2)
	parkingLot.VacateSpot(parkingSpot2, car2)

}
