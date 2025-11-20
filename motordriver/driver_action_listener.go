package motordriver

//Listen for any action request on Motor to perform from the client. For e.g. reset, zero reference, etc

import (
	channels "EtherCAT/channels"
	logger "EtherCAT/logger"
	"EtherCAT/motordriver/statusnotifier"
	"strconv"
)

func initDriverActionListener() {
	logger.Debug("starting driver action listener")
	channels.DriverActionChannel = make(chan channels.DriverAction, 100)
	channels.DriveActionChannelReady()
	//listen for any action to takes on driver.
	go listenDriverAction()
}

func stopDriverActionListener() {
	channels.NotifyMotorDriver("EXIT_DRIVE_LISTENER", "", "", 0)
}

/**
function listen to channel DriverActionChannel. Any one can write actions to this channel and this function
will channel the action to the motor driver.
**/
func listenDriverAction() {
	masterDevices := getMasterDevices()
	device := masterDevices[0]
	for {
		msg := <-channels.DriverActionChannel

		switch msg.Action {
		case channels.RESET:
			performSysReset(true)
			// if !HasDriverConnected() {
			// 	InitMaster()
			// }
			// ResetDriver(masterDevices)
		case channels.MANUAL_JOG:
			notifyDriverStatusWithWait("rotation_direction", strconv.Itoa(msg.Direction), device)
			ManualJog(device, msg.Direction)
		case channels.STOP_JOG:
			StopJog(device)
			ResetDriver(masterDevices)
		case channels.ZERO_REF:
			go moveToZero(device)
		case channels.STEP_MODE_ENABLE:
			configureDriver(device)
		case channels.STEP_MODE:
			pos, _ := strconv.ParseFloat(msg.Value, 64)
			notifyDriverStatusWithWait("rotation_direction", strconv.Itoa(msg.Direction), device)
			stepMode(device, pos)
		case channels.SET_RPM:
			rpm, _ := strconv.ParseInt(msg.Value, 0, 32)
			setRpm(device, int(rpm))
		case channels.MOVE_TO_POSITION:
			degree, _ := strconv.ParseFloat(msg.Value, 64)
			//run moveMotorToDegree as go routine, so that this listener can continue listening other events
			//such as emergency etc.
			go moveMotorToDegree(device, degree)
		case channels.START_EXECUTION:
			logger.Trace("program exec started")
			notifyDriverStatus("reset", "", device)
		case channels.POSITION_MODE:
			notifyDriverStatus("mode", msg.Value, device)
		case channels.SHORTEST_PATH_ENABLED:
			notifyDriverStatus("shortest_path_enable", msg.Value, device)
		case channels.EMERGENCY:
			stopECSCheck()
			emergency(device)
			PowerOffAll(masterDevices)
			statusnotifier.SocketMessage("emergency_done", "emergency completed")
			statusnotifier.Alarm("Software Emergency pressed")
		case channels.PROGRAM_EXEC_COMPLETED:
			logger.Trace("program exec completed")
			notifyDriverStatus("reset", "", device)
		case channels.FAST_POWER_OFF:
			FastPowerOff(device)
		case channels.RESET_MULTI_TURN:
			resetMultiTurn(masterDevices)
		case channels.SET_WORK_OFFSET:
			notifyDriverStatusWithWait("workoffset", msg.Value, device)
		case channels.SETTINGS_CHANGED:
			applyClampIfSettingsChanged()
		case channels.STOP_PROGRAM_EXECUTION:
			stopECSCheck()
		case channels.EXIT_DRIVE_LISTENER:
			logger.Debug("stoping driver action listener")
			break
		default:
			logger.Error("listenDriverAction->unrecognized driver action type passed", msg.Action)
		}
	}
}

//doneDriverAction will feedback the command handlers about the completion of a command
//for eg. move to 90 degree, once move completed will feed back the handler that its done.
//So than command handlers can execute the next line of command
func doneDriverAction() {
	channels.NotifyCmdComplete()
}
