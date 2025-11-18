package vehicle

import "parkinglot2/parkingfarestrategy"

type Vehicle interface {
	GetVehicleType() string
	GetVehicleNumberPlate() string
	GetFareCalculateStrategy() parkingfarestrategy.ParkingFareStrategy
}

type BaseVehicle struct {
	VehicleType         string
	VehicleNumberPlate  string
	VehicleFareStrategy parkingfarestrategy.ParkingFareStrategy
}

func (b *BaseVehicle) GetVehicleType() string        { return b.VehicleType }
func (b *BaseVehicle) GetVehicleNumberPlate() string { return b.VehicleType }
func (b *BaseVehicle) GetFareCalculateStrategy() parkingfarestrategy.ParkingFareStrategy {
	return b.VehicleFareStrategy
}

type CarTypeVehicle struct {
	BaseVehicle
}

func NewCarTypeVehicle(VehicleType, VehicleNumberPlate string, vehiclefarestrategy parkingfarestrategy.ParkingFareStrategy) Vehicle {
	return &CarTypeVehicle{
		BaseVehicle{VehicleType: VehicleType, VehicleNumberPlate: VehicleNumberPlate, VehicleFareStrategy: vehiclefarestrategy},
	}
}

type BikeTypeVehicle struct {
	BaseVehicle
}

func NewBikeTypeVehicle(VehicleType, VehicleNumberPlate string, vehiclefarestrategy parkingfarestrategy.ParkingFareStrategy) Vehicle {
	return &BikeTypeVehicle{
		BaseVehicle{VehicleType: VehicleType, VehicleNumberPlate: VehicleNumberPlate, VehicleFareStrategy: vehiclefarestrategy},
	}
}

type OtherTypeVehicle struct {
	BaseVehicle
}

func NewOtherTypeVehicle(VehicleType, VehicleNumberPlate string, vehiclefarestrategy parkingfarestrategy.ParkingFareStrategy) Vehicle {
	return &OtherTypeVehicle{
		BaseVehicle{VehicleType: VehicleType, VehicleNumberPlate: VehicleNumberPlate, VehicleFareStrategy: vehiclefarestrategy},
	}
}
