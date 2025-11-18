package parkinglot

import (
	"fmt"
	parkingspot "parkinglot2/parkinngspot"
	"parkinglot2/vehicle"
)

type ParkingLot struct {
	ParkingSpotList []parkingspot.ParkingSpot
}

func NewParkingLot(spots []parkingspot.ParkingSpot) ParkingLot {
	return ParkingLot{ParkingSpotList: spots}
}

func (pl *ParkingLot) FindAvailableSpot(vehicleType string) parkingspot.ParkingSpot {
	for _, spot := range pl.ParkingSpotList {
		if !spot.IsSpotOccupied() && spot.GetSpotType() == vehicleType {
			return spot
		}
	}
	return nil // No available spot
}

func (pl *ParkingLot) ParkVehicle(vehicle vehicle.Vehicle) parkingspot.ParkingSpot {
	spot := pl.FindAvailableSpot(vehicle.GetVehicleType())
	if spot != nil {
		err := spot.ParkVehicle(vehicle)
		if err == nil {
			fmt.Println("Vehicle parked successfully in spot:", spot.GetSpotNumber())
			return spot
		}
	}
	fmt.Println("No parking spots available for", vehicle.GetVehicleType(), "!")
	return nil
}

func (pl *ParkingLot) VacateSpot(spot parkingspot.ParkingSpot, vehicle vehicle.Vehicle) {
	if spot != nil && spot.IsSpotOccupied() && spot.GetVehicle() == vehicle {
		_ = spot.VacantSpot()
		fmt.Println(vehicle.GetVehicleType(), "vacated the spot:", spot.GetSpotNumber())
	} else {
		fmt.Println("Invalid operation! Either the spot is already vacant or the vehicle does not match.")
	}
}

// Method to find a spot by its number
func (pl *ParkingLot) GetSpotByNumber(spotNumber int) parkingspot.ParkingSpot {
	for _, spot := range pl.ParkingSpotList {
		if spot.GetSpotNumber() == spotNumber {
			return spot
		}
	}
	return nil
}

// Getter for parking spots
func (pl *ParkingLot) GetParkingSpots() []parkingspot.ParkingSpot {
	return pl.ParkingSpotList
}
