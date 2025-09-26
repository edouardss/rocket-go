package main

import (
	"context"
	"fmt"
	"rocketgo"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/resource"
	sensor "go.viam.com/rdk/components/sensor"
)

func main() {
	err := realMain()
	if err != nil {
		panic(err)
	}
}

func realMain() error {
	ctx := context.Background()
	logger := logging.NewLogger("cli")

	deps := resource.Dependencies{}

	// Example: Create an IMU sensor
	imuCfg := &rocketgo.IMUConfig{
		I2CAddress: 104,
		Units:      "metric",
		SampleRate: 100,
	}

	imu, err := rocketgo.NewIMUSensor(ctx, deps, sensor.Named("imu-sensor"), imuCfg, logger)
	if err != nil {
		return fmt.Errorf("failed to create IMU sensor: %v", err)
	}
	defer imu.Close(ctx)

	// Read sensor data
	readings, err := imu.Readings(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to read IMU data: %v", err)
	}

	fmt.Printf("IMU Readings: %+v\n", readings)

	return nil
}
