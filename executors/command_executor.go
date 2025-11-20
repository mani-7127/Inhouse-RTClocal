package executors

// h "EtherCAT/executors/comandhandlers"
import (
	"EtherCAT/channels"
	h "EtherCAT/commands"
	parsers "EtherCAT/configparser"
	dt "EtherCAT/datatypes"
	"EtherCAT/licensechecker"
	"EtherCAT/logger"
	"EtherCAT/settings"
	"errors"
	"path/filepath"
	"reflect"
	"time"

	"os"
	"strconv"
	"strings"
	"encoding/json"
)

var funcMap map[string]h.Handler
var yamlConfig dt.YamlConfig
var hasYmlLoaded bool
var execContext dt.ExecutionContext

// Initialize executors to load plugins and parse execution yaml file.
func Initialize() error {
	//Load command plugins from plugins folder
	var err error
	funcMap, err = loadCommandPlugins()
	if err != nil {
		return err
	}
	//yml config of the function/command mapping
	_, err = loadYmlConfig()
	if err != nil {
		channels.SendAlarm(err.Error())
		return err
	}
	execContext.CommandMaps = yamlConfig.Execution
	execContext.ExecutionMode = "continuous"
	execContext.CurrentExecCommandLine = 0
	listenCommandExecInput(&execContext)
	channels.SendAlarm("No Alarms")
	execContext.Reset()
	return nil
}

func loadYmlConfig() (dt.YamlConfig, error) {
	if hasYmlLoaded == false {
		var err error
		yamlConfig, err = parsers.ParseExececutionConfigYML()
		if err != nil {
			return yamlConfig, err
		}
		hasYmlLoaded = true
	}
	return yamlConfig, nil
}

func validateLicenseBeforeRun() error {
	licErr := licensechecker.CheckLicense(false)
	if licErr != nil {
		channels.SendAlarm(licErr.Error())
		return licErr
	}
	return nil
}

func setDriveSettings() {
	allSettings := settings.GetAllSettings()
	execdriveSettings := make(map[string]dt.DriveSetting)
	for k, v := range allSettings {
		setting := dt.DriveSetting{POTLimit: v.POT, NOTLimit: v.NOT, ConfiguredWorkOffset: v.GetWorkOffset()}
		execdriveSettings[k] = setting
	}
	execContext.DriveSettings = execdriveSettings
}

// CompileProgram will compile the program before saving the program.
// this is to ensure the commands satisfy the syntax and requirements
func CompileProgram(fileName string) error {
	commands, err := createCommands(fileName)
	if err != nil {
		return err
	}
	errVerify := canExecuteGivenCommands(commands)
	if errVerify != nil {
		return errVerify
	}
	return nil
}

/*
RunCodeFile accepts the code file path and parse the code. Accepts the file path to the code file.

checks whether the code can be executed, if not returns the error.
If all good then execute the codes
*/
func RunCodeFile(fileName string) error {
	file := filepath.Base(fileName)
	logger.Info("executing program file", file)

	channels.SendAlarm("No Alarms")
	if licErr := validateLicenseBeforeRun(); licErr != nil {
		return licErr
	}
	execContext.PrepareExecutingFile(fileName)
	commands, err := createCommands(fileName)
	if err != nil {
		return err
	}



	setDriveSettings()
	drvSettings := settings.GetDriverSettings("A")
	execContext.ECSEnabled = drvSettings.ECS
	execContext.StopExecution = false
	panicAfter = 0
	//validate and notify driver about program start if starting from begining.
	//if in midway then no need to do any thing
	if execContext.NextLineWhenStopped <= 0 {
		channels.NotifyMotorDriver(channels.START_EXECUTION, "", "", 0)
		ResetExecutingProgram()
		errVerify := canExecuteGivenCommands(commands)
		if errVerify != nil {
			channels.SendAlarm(errVerify.Error())
			return errVerify
		}
	}
	if drvSettings.POT > 0 && drvSettings.NOT < 0 {
		isG68 := false
		for _, command := range commands {
			if command.Cmd == "G68" {
				isG68 = true
				break
			}
		}
		if !isG68 {
			channels.SendAlarm("Please enter \"G68;\" command in the program")
			return errors.New("Please enter \"G68;\" command in the program")
		}
	}

	logger.Trace("executing commands from", execContext.NextLineWhenStopped)
	execContext.Commands = commands
	execErr := executeCommands(commands, execContext.NextLineWhenStopped) //execContext.NextCmdLineToExec
	if !execContext.StopExecution {
		channels.NotifyMotorDriver(channels.PROGRAM_EXEC_COMPLETED, "", "A", 0)
		ResetExecutingProgram()
	}
	channels.NotifyUIProgramCompleted()
	return execErr
}

// ResetExecutingProgram do all the cleanup activity to reset after finishing up the program
func ResetExecutingProgram() {
	execContext.Reset()
	execContext.StopExecution = false
}

// canExecuteGivenCommands will check whether the given commands can be executed
// the commands runs in a trial mode and will not send any commands to the driver.
func canExecuteGivenCommands(commands []dt.Command) error {
	execContext.Reset()
	execContext.ActivateTrialMode()
	logger.Info("running in trial mode to verify the commands")
	execVerifyErr := executeCommands(commands, 0)
	if execVerifyErr != nil {
		return execVerifyErr
	}
	logger.Info("trial run completed, commands ok.")
	execContext.DeActivateTrialMode()
	execContext.Reset()
	return nil
}

// executeCommands executes an array of commands
func executeCommands(commands []dt.Command, nextCommandIndex int) error {
	if execContext.LoopCount <= 0 {
		if nextCommandIndex < 0 || (nextCommandIndex >= len(commands)) {
			logger.Trace("command execution completed")
			return nil
		}
	} else {
		nextCommandIndex = nextCommandIndex - 1
		execContext.CurrentExecCommandLine = nextCommandIndex
	}

	//Execute the single command based on the index
	waitForNextBlock, err := executeCommand(commands[nextCommandIndex], &execContext, nextCommandIndex)
	if err != nil {
		return err
	}

	if waitForNextBlock && !execContext.TrialModeActive {

		// Always advance to next line when block completes.
		execContext.NextCmdLineToExec = nextCommandIndex + 1
	
		// Persist next safe point
		_ = saveLastLineAtomic(nextCommandIndex + 1)
		execContext.NextLineWhenStopped = nextCommandIndex + 1
	
		if nextCommandIndex <= len(commands) {
			if execContext.LoopCount <= 0 {
				logger.Debug("wait for next block")
				execContext.WaitExecuteNextCommand()
			}
		} else {
			execContext.NextLineWhenStopped = 0
		}
	}
	
	//program execution stopped, either commanded by ui or pot/not limit reached
	if execContext.StopExecution {
		if execContext.HasResetted {
			execContext.NextLineWhenStopped = 0
		} else {
			//if waiting ecs then stop program received, rather than going next line, start from the current line itself.
			//Otherwise the current line will be skipped and go to next line.
			if execContext.WaitingForECS {
				execContext.NextLineWhenStopped = nextCommandIndex
			} else {
				execContext.NextLineWhenStopped = nextCommandIndex + 1
			}
			logger.Debug("stopping execution at line# ", execContext.NextLineWhenStopped)
		}

		// Persist the resume point on stop (safe point).
		_ = saveLastLineAtomic(execContext.NextLineWhenStopped)

		return nil
	}
	//NextCmdLineToExec in the exeContext is set by the command handler.
	//for e.g. loop command will set the NextCmdLineToExec backward and start exec again.
	//M99 can set the execution again from start.
	logger.Info("LINE END | cur=", nextCommandIndex,
    " nextCmd=", execContext.NextCmdLineToExec,
    " nextStop=", execContext.NextLineWhenStopped,
    " stop=", execContext.StopExecution,
    " waitingECS=", execContext.WaitingForECS,
    " loop=", execContext.LoopCount)
	return executeCommands(commands, execContext.NextCmdLineToExec)
}

// executeCommand execute one command at a time
func executeCommand(cmd dt.Command, execContext *dt.ExecutionContext, currentCmdIndex int) (bool, error) {
	//pass the command for e.g. G01, G90 etc and get the function to execute based on yml config
	commandToExec := yamlConfig.Execution.GetCommand(cmd.Cmd)
	cmd.Description = commandToExec.Description
	execContext.CurrentExecCommandLine = currentCmdIndex
	//get the func to execute based on the func configured in yml
	funcToExec := funcMap[commandToExec.Func]
	err := isAValidHandler(funcToExec, cmd.Cmd)
	if err != nil {
		return false, err
	}
	if funcToExec != nil {
		if !execContext.TrialModeActive {
			logger.Info("executing line:", cmd.CodeLineNumber, "command:", cmd.Cmd)
			for i := 0; i < 4; i++ {
				channels.SendLineNumber(cmd.CodeLineNumber)
				time.Sleep(time.Duration(10) * time.Millisecond)
			}
		}
		cmd.ConsiderInBlockExecution = commandToExec.ConsiderInBlockExecution
		results := funcToExec.Handle(cmd, execContext)
		if execContext.Err != nil {
			logger.Error("Error executing command " + cmd.Cmd)
			logger.Error(execContext.Err)
			return false, execContext.Err
		}
		execLineErr := executeInLineParamFunction(funcToExec, cmd, execContext, results)
		if execLineErr != nil {
			return false, execLineErr
		}
	}
	waitForNextBlock := false
	if commandToExec.ConsiderInBlockExecution == 1 {
		waitForNextBlock = true
	}
	return waitForNextBlock, nil
}

func isAValidHandler(funcToExec h.Handler, funcName string) error {
	if funcName == "invalidCommand" {
		return errors.New("Unable to find command processor for " + funcName)
	}
	if funcToExec == nil || (reflect.ValueOf(funcToExec).Kind() == reflect.Ptr && reflect.ValueOf(funcToExec).IsNil()) {
		return errors.New("Unable to find command processor for " + funcName)
	}
	return nil
}

var panicAfter int

// executeInLineParamFunction if more than one command in a line, this function will execute them as single command
func executeInLineParamFunction(funcToExec h.Handler, cmd dt.Command, execContext *dt.ExecutionContext, returnedResults []dt.ExecutionResult) error {
	//iterate through the results and execute returned results based on the requirements
	if len(returnedResults) <= 0 {
		return nil
	}

	for _, result := range returnedResults {
		if result.ShouldExecute {
			paramToExec := funcMap[result.Cmd.Func]
			if paramToExec != nil {
				childResults := paramToExec.Handle(result.Cmd, execContext)
				if execContext.Err != nil {
					logger.Error("Error executing command " + cmd.Cmd)
					logger.Error(execContext.Err)
					return execContext.Err
				}
				if result.Cmd.ConsiderInBlockExecution == 1 {
					execContext.WaitExecuteNextCommand()
				}
				return executeInLineParamFunction(paramToExec, result.Cmd, execContext, childResults)
			}
		} else {
			// fmt.Println(result.Description)
			// logger.Debug(result.Description)
			// if result.Description == "enable incremental/relative position mode" {
			// 	panicAfter++
			// }
			// if panicAfter > 3 {
			// 	panic("solve this error")
			// }
		}
	}
	return nil
}

// -----------------------------
// Persistence helpers (atomic)
// -----------------------------

const lastLineFile = "/mnt/app/jamun/settings/last_line.txt"

func saveLastLineAtomic(n int) error {
	tmpFile := lastLineFile + ".tmp"
	finalFile := lastLineFile

	// Write to temp file
	err := os.WriteFile(tmpFile, []byte(strconv.Itoa(n)), 0644)
	if err != nil {
		return err
	}

	// Atomic rename (instant, OS-level)
	return os.Rename(tmpFile, finalFile)
}

// In readLastLine
func readLastLine() (int, error) {
	content, err := os.ReadFile(lastLineFile)
	if err != nil {
		if os.IsNotExist(err) {
			// If the file doesn't exist, it's not an error; it just means we start from the beginning.
			return 0, nil
		}
		return 0, err
	}

	lineStr := strings.TrimSpace(string(content))
	if lineStr == "" {
		return 0, nil
	}
	lineNumber, err := strconv.Atoi(lineStr)
	if err != nil {
		return 0, err
	}
	return lineNumber, nil
}

func UpdateLastLineFromJSON() {
	type UserLine struct {
		UserLine string `json:"user_line"`
	}

	data, err := os.ReadFile("/mnt/app/jamun/settings/userline.json")
	if err != nil {
		logger.Error("RefreshLineFromJSON: failed to read userline.json:", err)
		return
	}

	var ul UserLine
	if err := json.Unmarshal(data, &ul); err != nil {
		logger.Error("RefreshLineFromJSON: failed to parse userline.json:", err)
		return
	}

	cleanLine := strings.TrimSpace(ul.UserLine)
	if cleanLine == "" {
		logger.Warn("RefreshLineFromJSON: empty user_line in JSON")
		return
	}

	// Update last_line.txt
	if err := os.WriteFile(lastLineFile, []byte(cleanLine), 0644); err != nil {
		logger.Error("RefreshLineFromJSON: failed to update last_line.txt:", err)
		return
	}

	// Sync executor context
	lastLine, err := readLastLine()
	if err != nil {
		logger.Error("RefreshLineFromJSON: failed to re-read last_line.txt:", err)
		return
	}

	execContext.NextLineWhenStopped = lastLine
	logger.Info("🔄 Refreshed execContext.NextLineWhenStopped from userline.json:", lastLine)
}
