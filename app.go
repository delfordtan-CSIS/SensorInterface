package main

import (
	"context"
	"fmt"
	modbus "sveltetemplate/Modbus"
	"time"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func ConnectModbus() {
	modbuserr := modbus.EthModbusConnect(ethIPAdd, modbusTimeout)

	if modbuserr != nil {
		fmt.Println(modbuserr)
	}

	for {

		modbuserr = modbus.ModbusClient.Open()

		if modbuserr != nil {
			fmt.Println(modbuserr)
		}
		modbuserr = modbus.ModbusClient.Close()

		if modbuserr != nil {
			fmt.Println(modbuserr)
		}
		time.Sleep(200 * time.Millisecond)

	}
}
