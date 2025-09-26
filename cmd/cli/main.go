package main

import (
	"fmt"
	"rocketgo"
)

func main() {
	err := realMain()
	if err != nil {
		panic(err)
	}
}

func realMain() error {
	fmt.Println("Rocket Go Sensors Demo")
	fmt.Println("=====================")

	// Example 1: HX711 Loadcell Sensor
	fmt.Println("\n1. HX711 Loadcell Sensor")
	hx711Cfg := &rocketgo.HX711Config{
		Gain:             64,
		DOUTPin:          5,
		SCKPin:           6,
		NumberOfReadings: 3,
		TareOffset:       0.0,
	}

	hx711, err := rocketgo.NewHX711Sensor(hx711Cfg)
	if err != nil {
		fmt.Printf("Failed to create HX711 sensor: %v\n", err)
	} else {
		defer hx711.Close()
		readings, err := hx711.Readings()
		if err != nil {
			fmt.Printf("Failed to read HX711 data: %v\n", err)
		} else {
			fmt.Printf("HX711 Readings: %+v\n", readings)
		}
	}

	// Example 2: BMP Altitude Sensor
	fmt.Println("\n2. BMP Altitude Sensor")
	bmpCfg := &rocketgo.BMPConfig{
		SeaLevelPressure: 101325,
		Units:            "metric",
	}

	bmp, err := rocketgo.NewBMPSensor(bmpCfg)
	if err != nil {
		fmt.Printf("Failed to create BMP sensor: %v\n", err)
	} else {
		defer bmp.Close()
		readings, err := bmp.Readings()
		if err != nil {
			fmt.Printf("Failed to read BMP data: %v\n", err)
		} else {
			fmt.Printf("BMP Readings: %+v\n", readings)
		}
	}

	// Example 3: IMU Sensor
	fmt.Println("\n3. IMU Sensor")
	imuCfg := &rocketgo.IMUConfig{
		I2CAddress: 104,
		Units:      "metric",
		SampleRate: 100,
	}

	imu, err := rocketgo.NewIMUSensor(imuCfg)
	if err != nil {
		fmt.Printf("Failed to create IMU sensor: %v\n", err)
	} else {
		defer imu.Close()
		readings, err := imu.Readings()
		if err != nil {
			fmt.Printf("Failed to read IMU data: %v\n", err)
		} else {
			fmt.Printf("IMU Readings: %+v\n", readings)
		}
	}

	fmt.Println("\nDemo completed!")
	return nil
}
