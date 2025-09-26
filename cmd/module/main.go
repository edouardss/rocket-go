package main

import (
	"rocketgo"

	sensor "go.viam.com/rdk/components/sensor"
	"go.viam.com/rdk/module"
	"go.viam.com/rdk/resource"
)

func main() {
	// Register all three sensor models
	module.ModularMain(
		resource.APIModel{API: sensor.API, Model: rocketgo.HX711Loadcell},
		resource.APIModel{API: sensor.API, Model: rocketgo.BMPAltitude},
		resource.APIModel{API: sensor.API, Model: rocketgo.IMUSensor},
	)
}
