package parkingspot

import (
	"errors"
	"parkinglot2/vehicle"
)

type ParkingSpot interface {
	GetSpotType() string
	IsSpotOccupied() bool
	ParkVehicle(vehice vehicle.Vehicle) error
	VacantSpot() error
	GetSpotNumber() int
	GetVehicle() vehicle.Vehicle
}

type BaseSpotType struct {
	SpotType   string
	IsSpotfree bool
	Vehicle    vehicle.Vehicle
	SpotNumber int
}

func (b *BaseSpotType) GetSpotType() string         { return b.SpotType }
func (b *BaseSpotType) IsSpotOccupied() bool        { return !b.IsSpotfree }
func (b *BaseSpotType) GetSpotNumber() int          { return b.SpotNumber }
func (b *BaseSpotType) GetVehicle() vehicle.Vehicle { return b.Vehicle }

func (b *BaseSpotType) ParkVehicle(veh vehicle.Vehicle) error {
	if b.SpotType != veh.GetVehicleType() {
		return errors.New("vehicle type does not match spot type")
	}
	if b.IsSpotOccupied() {
		return errors.New("spot is already occupied")
	}
	b.Vehicle = veh
	b.IsSpotfree = false
	return nil
}

func (b *BaseSpotType) VacantSpot() error {
	if b.IsSpotfree {
		return errors.New("spot is already vacant")
	}
	b.Vehicle = nil
	b.IsSpotfree = true
	return nil
}

type CarSpot struct {
	BaseSpotType
}

func NewCarSpot(spotnumber int, spotType string) ParkingSpot {
	return &CarSpot{BaseSpotType{SpotType: spotType, IsSpotfree: true, SpotNumber: spotnumber}}
}

type BikeSpot struct {
	BaseSpotType
}

func NewBikeSpot(spotnumber int, spotType string) ParkingSpot {
	return &BikeSpot{BaseSpotType{SpotType: spotType, IsSpotfree: true, SpotNumber: spotnumber}}
}
