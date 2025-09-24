package modbus

import (
	"fmt"
	"math"
	"time"

	"github.com/simonvetter/modbus"
)

var (
	ModbusClient *modbus.ModbusClient
	modbusErr    error
	version      = "1.0"
)

func CheckVersion() string {
	return version
}

// actually Modbus RTU
func RtuModbusConnect(url string, speed uint, databits uint, parity uint, stopbits uint, timeout time.Duration) error {
	var err error
	ModbusClient, err = modbus.NewClient(&modbus.ClientConfiguration{
		URL:      url,
		Speed:    speed,    // default
		DataBits: databits, // default, optional
		Parity:   parity,   // default, optional
		StopBits: stopbits, // default if no parity, optional
		Timeout:  timeout,
	})

	ModbusClient.SetEncoding(modbus.BIG_ENDIAN, modbus.LOW_WORD_FIRST)
	if err != nil {
		// error out if client creation failed
		fmt.Println("Modbus connection failed.")
		fmt.Println(err)
		return err
	}
	fmt.Println("HI")
	return nil
}

func EthModbusConnect(url string, timeout time.Duration) error {
	var err error
	ModbusClient, err = modbus.NewClient(&modbus.ClientConfiguration{
		URL:     url,
		Timeout: timeout,
	})
	ModbusClient.SetEncoding(modbus.BIG_ENDIAN, modbus.LOW_WORD_FIRST)
	if err != nil {
		// error out if client creation failed
		fmt.Println("Modbus connection failed.")
		fmt.Println(err)
		return nil
	}
	return err
}

func WriteSingleModbus(addr uint16, value uint16) error {

	err := ModbusClient.WriteRegister(addr, value)
	if modbusErr != nil {
		fmt.Println("Modbus error: ", modbusErr)
	}
	return err
}

func WriteMultipleModbus(addr uint16, values []uint16) error {

	err := ModbusClient.WriteRegisters(addr, values)
	if modbusErr != nil {
		fmt.Println("Modbus error: ", modbusErr)
	}
	return err
}

func CheckSingleModbus(addr uint16) (uint16, error) {
	var reg16 uint16
	var err error
	reg16, err = ModbusClient.ReadRegister(addr, modbus.HOLDING_REGISTER)
	if modbusErr != nil {
		reg16 = 0
	}
	return reg16, err
}

func CheckMultipleModbus(addr uint16, num uint16) ([]uint16, error) {
	var reg16 []uint16
	var err error
	reg16, err = ModbusClient.ReadRegisters(addr, num, modbus.HOLDING_REGISTER)
	if modbusErr != nil {
		fmt.Println("Modbus error: ", modbusErr)
	}
	return reg16, err
}

func EthCheckModbusBit(addr uint16, bit uint16) (bool, error) {
	var reg16 uint16
	var result bool
	var err error
	reg16, err = ModbusClient.ReadRegister(addr, modbus.HOLDING_REGISTER)
	if modbusErr != nil {

	} else {

		result = checkBit(reg16, bit)

	}
	return result, err
}

func checkBit(value uint16, bit uint16) bool {
	var result bool
	if (value>>bit)%2 == 1 {
		result = true
	} else {
		result = false
	}
	return result
}

func BitsToWord(bits []uint16) uint16 {
	var result uint16 = 0
	for _, bit := range bits {
		result += uint16(math.Pow(2, float64(bit)))
	}
	return result
}
