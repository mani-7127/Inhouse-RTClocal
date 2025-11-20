package motordriver

/*
#cgo CFLAGS: -g -Wall -I/opt/etherlab/include -I/home/pi/gosrc/src/EtherCAT
#cgo LDFLAGS: -L/home/pi/gosrc/src/EtherCAT -L/opt/etherlab/lib/  -lethercatinterface -lethercat
#include "ecrt.h"
#include "ethercatinterface.h"

*/
import "C"
import (
	ethercatDevice "EtherCAT/ethercatdevicedatatypes"
	"EtherCAT/logger"
	"EtherCAT/motordriver/statusnotifier"
	"errors"
	"fmt"
	"time"
	"unsafe"
)

//MasterDevice holds all the master devices. For more check etherCatGateway.go
type MasterDevice struct {
	Master   *C.ec_master_t
	Position int
	Name     string
	Device   ethercatDevice.Device
}

//RequestMaster tries to check master exist
func RequestMaster(device ethercatDevice.Device) (*C.ec_master_t, error) {
	master0 := C.ecrt_request_master(C.uint(device.ID))
	if master0 == nil {
		return nil, errors.New("unable to find master ")
	}
	if master0 != nil {
		domain := C.ecrt_master_create_domain(master0)
		if domain == nil {
			logger.Error("domain is nil")
			return nil, errors.New("unable to create domain")
		}
		epos3 := C.ecrt_master_slave_config(master0, C.ushort(device.ID), C.ushort(device.Alias), C.uint(device.VendorID), C.uint(device.ProductCode))
		if epos3 == nil {
			logger.Error("failed to get slave config")
			return nil, errors.New("failed to get slave config")
		}
	}
	return master0, nil
}

//SDODownload will do ecrt_master_sdo_download operation. Writes the value to the driver.
func SDODownload(master *C.ec_master_t, position int, step ethercatDevice.Step) error {
	var uploadErr error

	valueToWrite, errValue := step.GetValue()
	if errValue != nil {
		return errValue
	}
	abortCode := 0
	dataSize := getSize(step)
	logger.Trace("ethercatGateway->", step.Name, "Addr:", fmt.Sprintf("%X", step.Address), "Indx:", fmt.Sprintf("%X", step.SubIndex), "Val:", valueToWrite, step.DataType)
	for retry := 0; retry < 5; retry++ {
		result := C.sdo_download(master, (C.uint16_t)(position), (C.uint16_t)(step.Address), (C.uint8_t)(step.SubIndex), (*C.uint8_t)(unsafe.Pointer(&valueToWrite)), dataSize, (*C.uint32_t)(unsafe.Pointer(&abortCode)))
		if result >= 0 {
			uploadErr = nil
			break
		} else {
			uploadErr = errors.New("error sending command to driver, step " + step.Name)
			time.Sleep(time.Duration(2) * time.Millisecond)
			logger.Info("retry sending command", step.Name, "retrial count", retry)
		}
	}
	if step.Delay > 0 {
		time.Sleep(time.Duration(step.Delay) * time.Microsecond)
	}
	if uploadErr != nil {
		logger.Error(uploadErr)
		statusnotifier.Alarm("Error sending command to driver, step " + step.Name)
	}
	return uploadErr
}

//SDOUpload will do ecrt_master_sdo_upload operation
func SDOUpload(master *C.ec_master_t, position int, step ethercatDevice.Step) (int32, error) {
	valueToWrite, errValue := step.GetValue()
	if errValue != nil {
		return 0, errValue
	}
	abortCode := 0
	dataSize := getSize(step)
	toPass := C.uint8_t(valueToWrite)
	// toPass := unsafe.Pointer(&valueToWrite)
	C.sdo_upload(master, (C.uint16_t)(position), (C.uint16_t)(step.Address), (C.uint8_t)(step.SubIndex), (*C.uint8_t)(&toPass), dataSize, (*C.uint32_t)(unsafe.Pointer(&abortCode)))
	// converted := (*uint32)(unsafe.Pointer(uintptr(toPass)))
	// fmt.Println("Driver status:", toPass)
	toReturn := int32(toPass)
	if step.Delay > 0 {
		time.Sleep(time.Duration(step.Delay) * time.Microsecond)
	}
	return toReturn, nil
}

//DrivePosition returns the position of the dive
func DrivePosition(master *C.ec_master_t, position int, step ethercatDevice.Step) (int32, error) {
	valueToWrite, errValue := step.GetValue()
	if errValue != nil {
		return 0, errValue
	}
	toPass := C.uint8_t(valueToWrite)
	pos := C.drivePosition(master, (C.uint16_t)(position), (C.uint16_t)(step.Address), (C.uint8_t)(step.SubIndex), (C.uint8_t)(toPass))

	return int32(pos), nil
}

//SDOUpload2 new version of sdo_upload, this function reads the value from the driver
func SDOUpload2(master *C.ec_master_t, position int, step ethercatDevice.Step) (int, error) {
	valueToWrite, errValue := step.GetValue()
	if errValue != nil {
		return 0, errValue
	}
	toPass := C.uint8_t(valueToWrite)
	dataSize := getSize(step)
	pos := C.sdo_upload2(master, (C.uint16_t)(position), (C.uint16_t)(step.Address), (C.uint8_t)(step.SubIndex), (C.uint8_t)(toPass), dataSize)
	time.Sleep(time.Duration(step.Delay) * time.Microsecond)
	return int(pos), nil
}

func getSize(step ethercatDevice.Step) C.size_t {
	dataSize := C.uint8Size()
	if step.DataType == "U32" {
		dataSize = C.uint32Size()
	} else if step.DataType == "U8" {
		dataSize = C.uint8Size()
	} else if step.DataType == "U16" {
		dataSize = C.uint16Size()
	} else if step.DataType == "UINT" {
		dataSize = C.unintSize()
	} else if step.DataType == "I16" {
		dataSize = C.int16Size()
	} else if step.DataType == "I32" {
		dataSize = C.int32Size()
	} else if step.DataType == "I8" {
		dataSize = C.int8Size()
	} else {
		dataSize = C.uint8Size()
	}

	return dataSize
}
