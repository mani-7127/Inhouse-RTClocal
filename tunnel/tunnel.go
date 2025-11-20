package tunnel

import (
	"EtherCAT/constants"
	"EtherCAT/helper"
	"EtherCAT/settings"
	"bufio"
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"
)

type Tunnel struct {
}

func NewTunnel() Tunnel {
	return Tunnel{}
}

func (t *Tunnel) StartSSH() (string, error) {
	_, err := t.changeTunnelState("STARTSSH")
	if err != nil {
		return "", err
	}

	//wait till the tunnel is established, once the tunnel is established
	//url or error should not be nil
	cnt := 0
	for {
		if cnt > 30 {
			return "", errors.New("unable to get the remote access url, try again")
		}
		url, err := t.getTunnelUrl(1)
		if url != "" || err != nil {
			return url, err
		}
		cnt++
		time.Sleep(time.Duration(1) * time.Second)
	}
}

func (t *Tunnel) StartHTTP() (string, error) {
	_, err := t.changeTunnelState("STARTHTTP")
	if err != nil {
		return "", err
	}

	//wait till the tunnel is established, once the tunnel is established
	//url or error should not be nil
	cnt := 0
	for {
		if cnt > 30 {
			return "", errors.New("unable to get the remote access url, try again")
		}
		url, err := t.getTunnelUrl(1)
		if url != "" || err != nil {
			return url, err
		}
		cnt++
		time.Sleep(time.Duration(1) * time.Second)
	}
}

func (t *Tunnel) Stop() {
	t.changeTunnelState("KILL")
}

func (t *Tunnel) changeTunnelState(command string) (string, error) {
	err := os.Chmod(helper.AppendWDPath("/scripts/tunnel.sh"), 0777)
	if err != nil {
		return "", err
	}
	env := settings.GetEnvSettings()
	c := exec.Command(helper.AppendWDPath("/scripts/tunnel.sh"), "-a", command, "-t", constants.NgrokAuthToken, "-p", env.TunnelAccess)
	stderr := &bytes.Buffer{}
	stdout := &bytes.Buffer{}
	c.Stderr = stderr
	c.Stdout = stdout
	if err := c.Run(); err != nil {
		return "", errors.New("Error: " + err.Error() + "|" + stderr.String())
	} else {
		return stdout.String(), nil
	}
}

func (t *Tunnel) getTunnelUrl(readCnt int) (string, error) {
	file, err := os.OpenFile(helper.AppendWDPath("/ngrok.log"), os.O_RDONLY, 0666)
	if err != nil {
		return "", err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	// scanner.Split(bufio.ScanLines)
	var line string

	for scanner.Scan() {
		line = scanner.Text()
		if strings.Contains(line, "url=tcp:") {
			break
		} else if strings.Contains(line, "obj=app err=") {
			errIndex := strings.LastIndex(line, "err=")
			errTxt := line[errIndex:]
			errTxt = strings.Replace(errTxt, "ngrok", "remote", -1)
			errTxt = strings.Replace(errTxt, "NGROK", "REMOTE", -1)
			return "", errors.New(errTxt)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	if line == "" {
		return "", nil
	}

	urlIndex := strings.LastIndex(line, "url")
	if urlIndex <= 0 {
		return "", nil
	}
	url := line[urlIndex:]
	url = strings.TrimPrefix(url, "url=tcp://")

	return url, nil
}
