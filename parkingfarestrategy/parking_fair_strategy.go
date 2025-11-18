package parkingfarestrategy

import (
	"parkinglot2/models"
	"strings"
)

type ParkingFareStrategy interface {
	CalcaulateFare(vehicaleType string, Duration int, durationType models.DurationType) float64
}

type BaseParkingFareStrategy struct {
}

func (b BaseParkingFareStrategy) CalcaulateFare(vehicaleType string, Duration int, durationType models.DurationType) float64 {
	vt := strings.ToLower(vehicaleType)

	switch vt {
	case "car":
		if durationType == models.HOURS {
			return 10.0 * float64(Duration)
		} else {
			return 10.0 * float64(Duration) * 24
		}
	case "bike":
		if durationType == models.HOURS {
			return 5.0 * float64(Duration)
		} else {
			return 5.0 * float64(Duration) * 24
		}

	case "auto":
		if durationType == models.HOURS {
			return 8.0 * float64(Duration)
		} else {
			return 8.0 * float64(Duration) * 24
		}
	default:
		if durationType == models.HOURS {
			return 15.0 * float64(Duration)
		} else {
			return 15.0 * float64(Duration) * 24
		}
	}

}

type PremimumParkingFareStrategy struct {
}

func (b PremimumParkingFareStrategy) CalcaulateFare(vehicaleType string, Duration int, durationType models.DurationType) float64 {
	vt := strings.ToLower(vehicaleType)

	switch vt {
	case "car":
		if durationType == models.HOURS {
			return 200.0 * float64(Duration)
		} else {
			return 20.0 * float64(Duration) * 24
		}
	case "bike":
		if durationType == models.HOURS {
			return 10.0 * float64(Duration)
		} else {
			return 10.0 * float64(Duration) * 24
		}

	case "auto":
		if durationType == models.HOURS {
			return 16.0 * float64(Duration)
		} else {
			return 16.0 * float64(Duration) * 24
		}
	default:
		if durationType == models.HOURS {
			return 30.0 * float64(Duration)
		} else {
			return 30.0 * float64(Duration) * 24
		}
	}

}
