package motordriver

func readInputSignal(masterDevice MasterDevice) (int, error) {
	// logger.Trace("read digital input signal of drive: ", masterDevice.Name)
	operation, err := GetEtherCATOperation("readinputsignal", masterDevice.Device.AddressConfigName)
	if err != nil {
		return 0, err
	}
	for _, step := range operation.Steps {
		if step.Action == "write" {
			SDODownload(masterDevice.Master, masterDevice.Position, step)
		} else {
			result, err2 := SDOUpload2(masterDevice.Master, masterDevice.Position, step)
			return result, err2
		}
	}
	return 0, nil
}

func readECSSignal(masterDevice MasterDevice) (int, error) {
	operation, err := GetEtherCATOperation("ecs", masterDevice.Device.AddressConfigName)
	if err != nil {
		return 0, err
	}
	for _, step := range operation.Steps {
		if step.Action == "write" {
			SDODownload(masterDevice.Master, masterDevice.Position, step)
		} else {
			result, err2 := SDOUpload2(masterDevice.Master, masterDevice.Position, step)
			return result, err2
		}
	}
	return 0, nil
}

func hardResetInput(masterDevice MasterDevice) (int, error) {
	operation, err := GetEtherCATOperation("hard_reset", masterDevice.Device.AddressConfigName)
	if err != nil {
		return 0, err
	}
	for _, step := range operation.Steps {
		if step.Action == "write" {
			SDODownload(masterDevice.Master, masterDevice.Position, step)
		} else {
			result, err2 := SDOUpload2(masterDevice.Master, masterDevice.Position, step)
			return result, err2
		}
	}
	return 0, nil
}
