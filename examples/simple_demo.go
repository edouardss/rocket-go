package main

import (
	"fmt"
	"time"

	"rocketgo"
)

func main() {
	fmt.Println("Rocket Go Sensors - Simple Demo")
	fmt.Println("===============================")

	// Example 1: HX711 Loadcell Sensor
	fmt.Println("\n1. HX711 Loadcell Sensor")
	fmt.Println("------------------------")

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

		// Take a few readings
		for i := 0; i < 3; i++ {
			readings, err := hx711.Readings()
			if err != nil {
				fmt.Printf("Failed to read HX711 data: %v\n", err)
			} else {
				fmt.Printf("Reading %d: Weight = %.3f kg, Raw = %.1f\n",
					i+1, readings["weight_kg"], readings["raw_value"])
			}
			time.Sleep(1 * time.Second)
		}

		// Perform tare
		fmt.Println("Performing tare...")
		tareResult, err := hx711.Tare()
		if err != nil {
			fmt.Printf("Failed to tare HX711: %v\n", err)
		} else {
			fmt.Printf("Tare result: %+v\n", tareResult)
		}
	}

	// Example 2: BMP Altitude Sensor
	fmt.Println("\n2. BMP Altitude Sensor")
	fmt.Println("----------------------")

	bmpCfg := &rocketgo.BMPConfig{
		SeaLevelPressure: 101325,
		Units:            "metric",
	}

	bmp, err := rocketgo.NewBMPSensor(bmpCfg)
	if err != nil {
		fmt.Printf("Failed to create BMP sensor: %v\n", err)
	} else {
		defer bmp.Close()

		// Take a few readings
		for i := 0; i < 3; i++ {
			readings, err := bmp.Readings()
			if err != nil {
				fmt.Printf("Failed to read BMP data: %v\n", err)
			} else {
				fmt.Printf("Reading %d: Pressure = %.1f Pa, Altitude = %.1f m, Temp = %.1f°C\n",
					i+1, readings["pressure_pa"], readings["altitude_m"], readings["temperature_c"])
			}
			time.Sleep(1 * time.Second)
		}

		// Perform tare
		fmt.Println("Performing tare...")
		tareResult, err := bmp.Tare()
		if err != nil {
			fmt.Printf("Failed to tare BMP: %v\n", err)
		} else {
			fmt.Printf("Tare result: %+v\n", tareResult)
		}
	}

	// Example 3: IMU Sensor
	fmt.Println("\n3. IMU Sensor")
	fmt.Println("-------------")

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

		// Take a few readings
		for i := 0; i < 3; i++ {
			readings, err := imu.Readings()
			if err != nil {
				fmt.Printf("Failed to read IMU data: %v\n", err)
			} else {
				fmt.Printf("Reading %d:\n", i+1)
				fmt.Printf("  Acceleration: X=%.3f, Y=%.3f, Z=%.3f m/s²\n",
					readings["acceleration_x_ms2"], readings["acceleration_y_ms2"], readings["acceleration_z_ms2"])
				fmt.Printf("  Gyroscope: X=%.3f, Y=%.3f, Z=%.3f rad/s\n",
					readings["angular_velocity_x_rads"], readings["angular_velocity_y_rads"], readings["angular_velocity_z_rads"])
				fmt.Printf("  Temperature: %.1f°C\n", readings["temperature_c"])
			}
			time.Sleep(1 * time.Second)
		}

		// Perform tare
		fmt.Println("Performing tare...")
		tareResult, err := imu.Tare()
		if err != nil {
			fmt.Printf("Failed to tare IMU: %v\n", err)
		} else {
			fmt.Printf("Tare result: %+v\n", tareResult)
		}
	}

	fmt.Println("\nDemo completed!")
}
