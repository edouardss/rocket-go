package rocketgo

import (
	"testing"
)

func TestHX711ConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  *HX711Config
		wantErr bool
	}{
		{
			name: "valid config with defaults",
			config: &HX711Config{
				Gain:             64,
				DOUTPin:          5,
				SCKPin:           6,
				NumberOfReadings: 3,
				TareOffset:       0.0,
			},
			wantErr: false,
		},
		{
			name: "invalid gain",
			config: &HX711Config{
				Gain: 100,
			},
			wantErr: true,
		},
		{
			name: "invalid dout pin",
			config: &HX711Config{
				DOUTPin: 50,
			},
			wantErr: true,
		},
		{
			name: "invalid sck pin",
			config: &HX711Config{
				SCKPin: 50,
			},
			wantErr: true,
		},
		{
			name: "invalid number of readings",
			config: &HX711Config{
				NumberOfReadings: 0,
			},
			wantErr: true,
		},
		{
			name: "invalid tare offset",
			config: &HX711Config{
				TareOffset: 1.0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("HX711Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBMPConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  *BMPConfig
		wantErr bool
	}{
		{
			name: "valid config with defaults",
			config: &BMPConfig{
				SeaLevelPressure: 101325,
				Units:            "metric",
			},
			wantErr: false,
		},
		{
			name: "valid imperial units",
			config: &BMPConfig{
				Units: "imperial",
			},
			wantErr: false,
		},
		{
			name: "invalid units",
			config: &BMPConfig{
				Units: "invalid",
			},
			wantErr: true,
		},
		{
			name: "negative sea level pressure",
			config: &BMPConfig{
				SeaLevelPressure: -1000,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("BMPConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIMUConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  *IMUConfig
		wantErr bool
	}{
		{
			name: "valid config with defaults",
			config: &IMUConfig{
				I2CAddress: 104,
				Units:      "metric",
				SampleRate: 100,
			},
			wantErr: false,
		},
		{
			name: "valid imperial units",
			config: &IMUConfig{
				Units:      "imperial",
				SampleRate: 100,
			},
			wantErr: false,
		},
		{
			name: "invalid units",
			config: &IMUConfig{
				Units: "invalid",
			},
			wantErr: true,
		},
		{
			name: "invalid I2C address",
			config: &IMUConfig{
				I2CAddress: 200,
			},
			wantErr: true,
		},
		{
			name: "invalid sample rate",
			config: &IMUConfig{
				SampleRate: 0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("IMUConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestHX711SensorCreation(t *testing.T) {
	// Test with nil config (should use defaults)
	sensor, err := NewHX711Sensor(nil)
	if err != nil {
		t.Errorf("NewHX711Sensor() with nil config failed: %v", err)
	}
	if sensor == nil {
		t.Error("NewHX711Sensor() returned nil sensor")
	}
	if sensor != nil {
		sensor.Close()
	}

	// Test with valid config
	config := &HX711Config{
		Gain:             128,
		DOUTPin:          7,
		SCKPin:           8,
		NumberOfReadings: 5,
		TareOffset:       -100.0,
	}

	sensor, err = NewHX711Sensor(config)
	if err != nil {
		t.Errorf("NewHX711Sensor() with valid config failed: %v", err)
	}
	if sensor == nil {
		t.Error("NewHX711Sensor() returned nil sensor")
	}
	if sensor != nil {
		sensor.Close()
	}
}

func TestBMPSensorCreation(t *testing.T) {
	// Test with nil config (should use defaults)
	sensor, err := NewBMPSensor(nil)
	if err != nil {
		t.Errorf("NewBMPSensor() with nil config failed: %v", err)
	}
	if sensor == nil {
		t.Error("NewBMPSensor() returned nil sensor")
	}
	if sensor != nil {
		sensor.Close()
	}

	// Test with valid config
	config := &BMPConfig{
		SeaLevelPressure: 102000,
		Units:            "imperial",
	}

	sensor, err = NewBMPSensor(config)
	if err != nil {
		t.Errorf("NewBMPSensor() with valid config failed: %v", err)
	}
	if sensor == nil {
		t.Error("NewBMPSensor() returned nil sensor")
	}
	if sensor != nil {
		sensor.Close()
	}
}

func TestIMUSensorCreation(t *testing.T) {
	// Test with nil config (should use defaults)
	sensor, err := NewIMUSensor(nil)
	if err != nil {
		t.Errorf("NewIMUSensor() with nil config failed: %v", err)
	}
	if sensor == nil {
		t.Error("NewIMUSensor() returned nil sensor")
	}
	if sensor != nil {
		sensor.Close()
	}

	// Test with valid config
	config := &IMUConfig{
		I2CAddress: 105,
		Units:      "imperial",
		SampleRate: 200,
	}

	sensor, err = NewIMUSensor(config)
	if err != nil {
		t.Errorf("NewIMUSensor() with valid config failed: %v", err)
	}
	if sensor == nil {
		t.Error("NewIMUSensor() returned nil sensor")
	}
	if sensor != nil {
		sensor.Close()
	}
}
