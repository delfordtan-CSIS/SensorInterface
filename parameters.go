package main

import (
	"fmt"
	"net/url"
	"time"

	"github.com/simonvetter/modbus"
)

var (
	sqlpass_para       = url.QueryEscape("12345")
	sqldbLocation_para = "./Parameters.db"
	dbname_para        = fmt.Sprintf("file:%s?_pragma_key=%s&_pragma_cipher_page_size=4096", sqldbLocation_para, sqlpass_para)
	sqldbLocation      = "./Data.db"
	dbname             = "./Data.db"
	// sqlpass            = url.QueryEscape("12345")
	// dbname             = fmt.Sprintf("file:%s?_pragma_key=%s&_pragma_cipher_page_size=4096", sqldbLocation, sqlpass)

	//Modbus Settings
	// ethIPAdd      string        = "tcp://192.168.0.176:502"
	ethIPAdd                    = "tcp://192.168.0.176:502"
	rtuAdd        string        = "rtu://./COM6"
	rtuSpeed      uint          = 19200
	rtuDataBits   uint          = 8
	rtuParity     uint          = modbus.PARITY_NONE
	rtuStopBits   uint          = 1
	modbusTimeout time.Duration = 300 * time.Millisecond

	//Profinet Settings
	//Profinet Bit Settings
	pI_InvStart      = [2]int{0, 0}
	pI_InvFaultReset = [2]int{0, 1}
	pI_DO1           = [2]int{0, 2}
	pI_DO2           = [2]int{0, 3}
	pI_Speed         = 1
	pO_InvRunning    = [2]int{2, 0}
	pO_InvFault      = [2]int{2, 1}
	pO_Freq          = 1
	pO_Curr          = 2
	pO_Pow           = 3
	pO_Vol           = 4
	pO_AO0           = 5
)
