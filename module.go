package rocketgo

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	sensor "go.viam.com/rdk/components/sensor"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/resource"
	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/conn/v3/i2c"
	"periph.io/x/conn/v3/i2c/i2creg"
	"periph.io/x/host/v3"
)

var (
	// Model definitions for all three sensors
	HX711Loadcell = resource.NewModel("edss", "rocket-go", "hx711-loadcell")
	BMPAltitude   = resource.NewModel("edss", "rocket-go", "bmp-altitude")
	IMUSensor     = resource.NewModel("edss", "rocket-go", "imu-sensor")

	errUnimplemented = errors.New("unimplemented")
)

func init() {
	// Initialize the host drivers
	host.Init()

	// Register all three sensor models
	resource.RegisterComponent(sensor.API, HX711Loadcell,
		resource.Registration[sensor.Sensor, *HX711Config]{
			Constructor: newHX711Sensor,
		},
	)

	resource.RegisterComponent(sensor.API, BMPAltitude,
		resource.Registration[sensor.Sensor, *BMPConfig]{
			Constructor: newBMPSensor,
		},
	)

	resource.RegisterComponent(sensor.API, IMUSensor,
		resource.Registration[sensor.Sensor, *IMUConfig]{
			Constructor: newIMUSensor,
		},
	)
}

// HX711 Loadcell Configuration
type HX711Config struct {
	Gain             int     `json:"gain,omitempty"`              // Gain for HX711 readings (32, 64, or 128)
	DOUTPin          int     `json:"doutPin,omitempty"`           // GPIO pin for data out (1-40)
	SCKPin           int     `json:"sckPin,omitempty"`            // GPIO pin for clock (1-40)
	NumberOfReadings int     `json:"numberOfReadings,omitempty"`  // Number of readings to take each time (1-99)
	TareOffset       float64 `json:"tare_offset,omitempty"`       // Offset value to subtract from readings (must be ≤ 0)
}

func (cfg *HX711Config) Validate(path string) ([]string, []string, error) {
	if cfg.Gain != 0 && cfg.Gain != 32 && cfg.Gain != 64 && cfg.Gain != 128 {
		return nil, nil, fmt.Errorf("gain must be 32, 64, or 128, got %d", cfg.Gain)
	}
	if cfg.DOUTPin < 1 || cfg.DOUTPin > 40 {
		return nil, nil, fmt.Errorf("doutPin must be between 1-40, got %d", cfg.DOUTPin)
	}
	if cfg.SCKPin < 1 || cfg.SCKPin > 40 {
		return nil, nil, fmt.Errorf("sckPin must be between 1-40, got %d", cfg.SCKPin)
	}
	if cfg.NumberOfReadings < 1 || cfg.NumberOfReadings > 99 {
		return nil, nil, fmt.Errorf("numberOfReadings must be between 1-99, got %d", cfg.NumberOfReadings)
	}
	if cfg.TareOffset > 0 {
		return nil, nil, fmt.Errorf("tare_offset must be ≤ 0, got %f", cfg.TareOffset)
	}
	return nil, nil, nil
}

// BMP Altitude Configuration
type BMPConfig struct {
	SeaLevelPressure int    `json:"sea_level_pressure,omitempty"` // Sea level pressure in Pa (default: 101325)
	Units            string `json:"units,omitempty"`              // "metric" or "imperial" (default: "metric")
}

func (cfg *BMPConfig) Validate(path string) ([]string, []string, error) {
	if cfg.Units != "" && cfg.Units != "metric" && cfg.Units != "imperial" {
		return nil, nil, fmt.Errorf("units must be 'metric' or 'imperial', got %s", cfg.Units)
	}
	if cfg.SeaLevelPressure < 0 {
		return nil, nil, fmt.Errorf("sea_level_pressure must be positive, got %d", cfg.SeaLevelPressure)
	}
	return nil, nil, nil
}

// IMU Sensor Configuration
type IMUConfig struct {
	I2CAddress int    `json:"i2c_address,omitempty"` // I2C address of the IMU sensor (default: 104/0x68)
	Units      string `json:"units,omitempty"`       // "metric" or "imperial" (default: "metric")
	SampleRate int    `json:"sample_rate,omitempty"` // Sample rate in Hz (default: 100)
}

func (cfg *IMUConfig) Validate(path string) ([]string, []string, error) {
	if cfg.Units != "" && cfg.Units != "metric" && cfg.Units != "imperial" {
		return nil, nil, fmt.Errorf("units must be 'metric' or 'imperial', got %s", cfg.Units)
	}
	if cfg.I2CAddress < 0 || cfg.I2CAddress > 127 {
		return nil, nil, fmt.Errorf("i2c_address must be between 0-127, got %d", cfg.I2CAddress)
	}
	if cfg.SampleRate < 1 {
		return nil, nil, fmt.Errorf("sample_rate must be positive, got %d", cfg.SampleRate)
	}
	return nil, nil, nil
}

// HX711 Loadcell Sensor Implementation
type hx711Sensor struct {
	resource.AlwaysRebuild
	name     resource.Name
	logger   logging.Logger
	cfg      *HX711Config
	doutPin  gpio.PinIO
	sckPin   gpio.PinIO
	mutex    sync.Mutex
	cancelCtx  context.Context
	cancelFunc func()
}

func newHX711Sensor(ctx context.Context, deps resource.Dependencies, rawConf resource.Config, logger logging.Logger) (sensor.Sensor, error) {
	conf, err := resource.NativeConfig[*HX711Config](rawConf)
	if err != nil {
		return nil, err
	}

	// Set defaults
	if conf.Gain == 0 {
		conf.Gain = 64
	}
	if conf.DOUTPin == 0 {
		conf.DOUTPin = 5
	}
	if conf.SCKPin == 0 {
		conf.SCKPin = 6
	}
	if conf.NumberOfReadings == 0 {
		conf.NumberOfReadings = 3
	}

	cancelCtx, cancelFunc := context.WithCancel(context.Background())

	s := &hx711Sensor{
		name:       rawConf.ResourceName(),
		logger:     logger,
		cfg:        conf,
		cancelCtx:  cancelCtx,
		cancelFunc: cancelFunc,
	}

	// Initialize GPIO pins
	doutPinName := fmt.Sprintf("GPIO%d", conf.DOUTPin)
	sckPinName := fmt.Sprintf("GPIO%d", conf.SCKPin)
	
	s.doutPin = gpioreg.ByName(doutPinName)
	if s.doutPin == nil {
		return nil, fmt.Errorf("failed to get GPIO pin %s", doutPinName)
	}
	s.doutPin.In(gpio.PullUp, gpio.NoEdge)

	s.sckPin = gpioreg.ByName(sckPinName)
	if s.sckPin == nil {
		return nil, fmt.Errorf("failed to get GPIO pin %s", sckPinName)
	}
	s.sckPin.Out(gpio.Low)

	return s, nil
}

func (s *hx711Sensor) Name() resource.Name {
	return s.name
}

func (s *hx711Sensor) Readings(ctx context.Context, extra map[string]interface{}) (map[string]interface{}, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Take multiple readings and average them
	var sum int64
	for i := 0; i < s.cfg.NumberOfReadings; i++ {
		value, err := s.readValue()
		if err != nil {
			return nil, err
		}
		sum += value
	}

	average := float64(sum) / float64(s.cfg.NumberOfReadings)
	
	// Apply tare offset
	weight := average + s.cfg.TareOffset
	
	// Convert to kg (this is a simplified conversion - real calibration would be needed)
	weightKg := weight / 1000.0

	return map[string]interface{}{
		"weight_kg": weightKg,
		"raw_value": average,
	}, nil
}

func (s *hx711Sensor) DoCommand(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
	if tare, ok := cmd["tare"]; ok && tare == map[string]interface{}{} {
		// Perform tare operation
		readings, err := s.Readings(ctx, nil)
		if err != nil {
			return nil, err
		}
		
		rawValue := readings["raw_value"].(float64)
		s.cfg.TareOffset = -rawValue
		
		return map[string]interface{}{
			"tare_offset": s.cfg.TareOffset,
			"message": "Tare completed successfully",
		}, nil
	}
	
	return nil, fmt.Errorf("unknown command")
}

func (s *hx711Sensor) Close(context.Context) error {
	s.cancelFunc()
	return nil
}

func (s *hx711Sensor) readValue() (int64, error) {
	// Wait for data ready
	for s.doutPin.Read() == gpio.High {
		time.Sleep(1 * time.Microsecond)
	}

	var value int64
	for i := 0; i < 24; i++ {
		s.sckPin.Out(gpio.High)
		time.Sleep(1 * time.Microsecond)
		
		if s.doutPin.Read() == gpio.High {
			value = (value << 1) | 1
		} else {
			value = value << 1
		}
		
		s.sckPin.Out(gpio.Low)
		time.Sleep(1 * time.Microsecond)
	}

	// Set gain
	for i := 0; i < int(math.Log2(float64(s.cfg.Gain))); i++ {
		s.sckPin.Out(gpio.High)
		time.Sleep(1 * time.Microsecond)
		s.sckPin.Out(gpio.Low)
		time.Sleep(1 * time.Microsecond)
	}

	// Convert to signed 24-bit value
	if value&0x800000 != 0 {
		value |= 0xFF000000
	}

	return value, nil
}

// BMP Altitude Sensor Implementation
type bmpSensor struct {
	resource.AlwaysRebuild
	name        resource.Name
	logger      logging.Logger
	cfg         *BMPConfig
	bus         i2c.BusCloser
	device      *i2c.Dev
	mutex       sync.Mutex
	cancelCtx   context.Context
	cancelFunc  func()
	pressureOffset float64
	altitudeOffset  float64
}

func newBMPSensor(ctx context.Context, deps resource.Dependencies, rawConf resource.Config, logger logging.Logger) (sensor.Sensor, error) {
	conf, err := resource.NativeConfig[*BMPConfig](rawConf)
	if err != nil {
		return nil, err
	}

	// Set defaults
	if conf.SeaLevelPressure == 0 {
		conf.SeaLevelPressure = 101325
	}
	if conf.Units == "" {
		conf.Units = "metric"
	}

	cancelCtx, cancelFunc := context.WithCancel(context.Background())

	s := &bmpSensor{
		name:       rawConf.ResourceName(),
		logger:     logger,
		cfg:        conf,
		cancelCtx:  cancelCtx,
		cancelFunc: cancelFunc,
	}

	// Initialize I2C bus
	bus, err := i2creg.Open("")
	if err != nil {
		return nil, fmt.Errorf("failed to open I2C bus: %v", err)
	}
	s.bus = bus

	// BMP280 default address is 0x76, BMP180 is 0x77
	s.device = &i2c.Dev{Addr: 0x76, Bus: bus}

	// Initialize sensor
	if err := s.initSensor(); err != nil {
		s.bus.Close()
		return nil, fmt.Errorf("failed to initialize BMP sensor: %v", err)
	}

	return s, nil
}

func (s *bmpSensor) Name() resource.Name {
	return s.name
}

func (s *bmpSensor) Readings(ctx context.Context, extra map[string]interface{}) (map[string]interface{}, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	pressure, temperature, err := s.readSensor()
	if err != nil {
		return nil, err
	}

	// Apply offset
	pressure -= s.pressureOffset
	
	// Calculate altitude using barometric formula
	altitude := s.calculateAltitude(pressure)
	altitude -= s.altitudeOffset

	result := map[string]interface{}{
		"pressure_pa": pressure,
		"altitude_m":  altitude,
		"temperature_c": temperature,
	}

	// Convert units if needed
	if s.cfg.Units == "imperial" {
		result["pressure_inhg"] = pressure * 0.0002953
		result["altitude_ft"] = altitude * 3.28084
		result["temperature_f"] = temperature*9.0/5.0 + 32.0
	}

	return result, nil
}

func (s *bmpSensor) DoCommand(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
	if tare, ok := cmd["tare"]; ok && tare == map[string]interface{}{} {
		// Perform tare operation
		readings, err := s.Readings(ctx, nil)
		if err != nil {
			return nil, err
		}
		
		s.pressureOffset = readings["pressure_pa"].(float64)
		s.altitudeOffset = readings["altitude_m"].(float64)
		
		return map[string]interface{}{
			"pressure_offset": s.pressureOffset,
			"altitude_offset": s.altitudeOffset,
			"message": "Tare completed successfully",
		}, nil
	}
	
	if reset, ok := cmd["reset_tare"]; ok && reset == map[string]interface{}{} {
		s.pressureOffset = 0
		s.altitudeOffset = 0
		return map[string]interface{}{
			"message": "Tare reset successfully",
		}, nil
	}
	
	return nil, fmt.Errorf("unknown command")
}

func (s *bmpSensor) Close(context.Context) error {
	s.cancelFunc()
	if s.bus != nil {
		return s.bus.Close()
	}
	return nil
}

func (s *bmpSensor) initSensor() error {
	// Reset sensor
	writeBuf := []byte{0xE0, 0xB6}
	if err := s.device.Tx(writeBuf, nil); err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)

	// Read calibration data (simplified - real implementation would read all calibration registers)
	readBuf := make([]byte, 24)
	if err := s.device.Tx([]byte{0x88}, readBuf); err != nil {
		return err
	}

	return nil
}

func (s *bmpSensor) readSensor() (float64, float64, error) {
	// Trigger temperature measurement
	writeBuf := []byte{0xF4, 0x2E}
	if err := s.device.Tx(writeBuf, nil); err != nil {
		return 0, 0, err
	}
	time.Sleep(5 * time.Millisecond)

	// Read temperature
	readBuf := make([]byte, 3)
	if err := s.device.Tx([]byte{0xF7}, readBuf); err != nil {
		return 0, 0, err
	}

	// Trigger pressure measurement
	writeBuf = []byte{0xF4, 0x34}
	if err := s.device.Tx(writeBuf, nil); err != nil {
		return 0, 0, err
	}
	time.Sleep(5 * time.Millisecond)

	// Read pressure
	readBuf = make([]byte, 6)
	if err := s.device.Tx([]byte{0xF7}, readBuf); err != nil {
		return 0, 0, err
	}

	// Convert raw values (simplified conversion)
	tempRaw := int32(binary.BigEndian.Uint16(readBuf[0:2]))
	pressRaw := int32(binary.BigEndian.Uint24(readBuf[3:6]))

	// Simplified conversion - real implementation would use proper calibration
	temperature := float64(tempRaw) / 100.0
	pressure := float64(pressRaw) / 100.0

	return pressure, temperature, nil
}

func (s *bmpSensor) calculateAltitude(pressure float64) float64 {
	// Barometric formula: h = 44330 * (1 - (P/P0)^(1/5.255))
	// where P0 is sea level pressure
	p0 := float64(s.cfg.SeaLevelPressure)
	altitude := 44330.0 * (1.0 - math.Pow(pressure/p0, 0.1903))
	return altitude
}

// IMU Sensor Implementation
type imuSensor struct {
	resource.AlwaysRebuild
	name       resource.Name
	logger     logging.Logger
	cfg        *IMUConfig
	bus        i2c.BusCloser
	device     *i2c.Dev
	mutex      sync.Mutex
	cancelCtx  context.Context
	cancelFunc func()
	accelOffset [3]float64
	gyroOffset  [3]float64
}

func newIMUSensor(ctx context.Context, deps resource.Dependencies, rawConf resource.Config, logger logging.Logger) (sensor.Sensor, error) {
	conf, err := resource.NativeConfig[*IMUConfig](rawConf)
	if err != nil {
		return nil, err
	}

	// Set defaults
	if conf.I2CAddress == 0 {
		conf.I2CAddress = 104 // 0x68
	}
	if conf.Units == "" {
		conf.Units = "metric"
	}
	if conf.SampleRate == 0 {
		conf.SampleRate = 100
	}

	cancelCtx, cancelFunc := context.WithCancel(context.Background())

	s := &imuSensor{
		name:       rawConf.ResourceName(),
		logger:     logger,
		cfg:        conf,
		cancelCtx:  cancelCtx,
		cancelFunc: cancelFunc,
	}

	// Initialize I2C bus
	bus, err := i2creg.Open("")
	if err != nil {
		return nil, fmt.Errorf("failed to open I2C bus: %v", err)
	}
	s.bus = bus

	// MPU6050/MPU9250 address
	s.device = &i2c.Dev{Addr: uint16(conf.I2CAddress), Bus: bus}

	// Initialize sensor
	if err := s.initSensor(); err != nil {
		s.bus.Close()
		return nil, fmt.Errorf("failed to initialize IMU sensor: %v", err)
	}

	return s, nil
}

func (s *imuSensor) Name() resource.Name {
	return s.name
}

func (s *imuSensor) Readings(ctx context.Context, extra map[string]interface{}) (map[string]interface{}, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	accel, gyro, temperature, err := s.readSensor()
	if err != nil {
		return nil, err
	}

	// Apply offsets
	for i := 0; i < 3; i++ {
		accel[i] -= s.accelOffset[i]
		gyro[i] -= s.gyroOffset[i]
	}

	result := map[string]interface{}{
		"acceleration_x_ms2": accel[0],
		"acceleration_y_ms2": accel[1],
		"acceleration_z_ms2": accel[2],
		"angular_velocity_x_rads": gyro[0],
		"angular_velocity_y_rads": gyro[1],
		"angular_velocity_z_rads": gyro[2],
		"temperature_c": temperature,
	}

	// Convert units if needed
	if s.cfg.Units == "imperial" {
		result["acceleration_x_fts2"] = accel[0] * 3.28084
		result["acceleration_y_fts2"] = accel[1] * 3.28084
		result["acceleration_z_fts2"] = accel[2] * 3.28084
		result["angular_velocity_x_degs"] = gyro[0] * 57.2958
		result["angular_velocity_y_degs"] = gyro[1] * 57.2958
		result["angular_velocity_z_degs"] = gyro[2] * 57.2958
		result["temperature_f"] = temperature*9.0/5.0 + 32.0
	}

	return result, nil
}

func (s *imuSensor) DoCommand(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
	if tare, ok := cmd["tare"]; ok && tare == map[string]interface{}{} {
		// Perform tare operation
		readings, err := s.Readings(ctx, nil)
		if err != nil {
			return nil, err
		}
		
		s.accelOffset[0] = readings["acceleration_x_ms2"].(float64)
		s.accelOffset[1] = readings["acceleration_y_ms2"].(float64)
		s.accelOffset[2] = readings["acceleration_z_ms2"].(float64)
		s.gyroOffset[0] = readings["angular_velocity_x_rads"].(float64)
		s.gyroOffset[1] = readings["angular_velocity_y_rads"].(float64)
		s.gyroOffset[2] = readings["angular_velocity_z_rads"].(float64)
		
		return map[string]interface{}{
			"accel_offset": s.accelOffset,
			"gyro_offset": s.gyroOffset,
			"message": "Tare completed successfully",
		}, nil
	}
	
	if reset, ok := cmd["reset_tare"]; ok && reset == map[string]interface{}{} {
		s.accelOffset = [3]float64{0, 0, 0}
		s.gyroOffset = [3]float64{0, 0, 0}
		return map[string]interface{}{
			"message": "Tare reset successfully",
		}, nil
	}
	
	return nil, fmt.Errorf("unknown command")
}

func (s *imuSensor) Close(context.Context) error {
	s.cancelFunc()
	if s.bus != nil {
		return s.bus.Close()
	}
	return nil
}

func (s *imuSensor) initSensor() error {
	// Reset sensor
	writeBuf := []byte{0x6B, 0x00}
	if err := s.device.Tx(writeBuf, nil); err != nil {
		return err
	}
	time.Sleep(100 * time.Millisecond)

	// Wake up sensor
	writeBuf = []byte{0x6B, 0x01}
	if err := s.device.Tx(writeBuf, nil); err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)

	// Set sample rate
	sampleRateDiv := int(1000.0 / float64(s.cfg.SampleRate)) - 1
	if sampleRateDiv < 0 {
		sampleRateDiv = 0
	}
	writeBuf = []byte{0x19, byte(sampleRateDiv)}
	if err := s.device.Tx(writeBuf, nil); err != nil {
		return err
	}

	return nil
}

func (s *imuSensor) readSensor() ([3]float64, [3]float64, float64, error) {
	// Read accelerometer and gyroscope data (14 bytes starting from 0x3B)
	readBuf := make([]byte, 14)
	if err := s.device.Tx([]byte{0x3B}, readBuf); err != nil {
		return [3]float64{}, [3]float64{}, 0, err
	}

	// Convert raw values to proper units
	// Accelerometer: ±2g range, 16-bit
	accel := [3]float64{
		float64(int16(binary.BigEndian.Uint16(readBuf[0:2]))) / 16384.0 * 9.81, // Convert to m/s²
		float64(int16(binary.BigEndian.Uint16(readBuf[2:4]))) / 16384.0 * 9.81,
		float64(int16(binary.BigEndian.Uint16(readBuf[4:6]))) / 16384.0 * 9.81,
	}

	// Temperature
	temp := float64(int16(binary.BigEndian.Uint16(readBuf[6:8])))/340.0 + 36.53

	// Gyroscope: ±250°/s range, 16-bit
	gyro := [3]float64{
		float64(int16(binary.BigEndian.Uint16(readBuf[8:10]))) / 131.0 * math.Pi / 180.0, // Convert to rad/s
		float64(int16(binary.BigEndian.Uint16(readBuf[10:12]))) / 131.0 * math.Pi / 180.0,
		float64(int16(binary.BigEndian.Uint16(readBuf[12:14]))) / 131.0 * math.Pi / 180.0,
	}

	return accel, gyro, temp, nil
}

// Constructor functions for external use
func NewHX711Sensor(ctx context.Context, deps resource.Dependencies, name resource.Name, conf *HX711Config, logger logging.Logger) (sensor.Sensor, error) {
	return newHX711Sensor(ctx, deps, resource.Config{Name: name}, logger)
}

func NewBMPSensor(ctx context.Context, deps resource.Dependencies, name resource.Name, conf *BMPConfig, logger logging.Logger) (sensor.Sensor, error) {
	return newBMPSensor(ctx, deps, resource.Config{Name: name}, logger)
}

func NewIMUSensor(ctx context.Context, deps resource.Dependencies, name resource.Name, conf *IMUConfig, logger logging.Logger) (sensor.Sensor, error) {
	return newIMUSensor(ctx, deps, resource.Config{Name: name}, logger)
}
