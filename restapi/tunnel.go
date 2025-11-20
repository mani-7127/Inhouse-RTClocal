package restapi

import (
	"EtherCAT/logger"
	"EtherCAT/tunnel"
	"encoding/json"
	"net/http"
)

func startSSHTunnel(w http.ResponseWriter, r *http.Request) {
	setupCorsResponse(&w, r)
	if (*r).Method == "OPTIONS" {
		return
	}
	if (*r).Method == "POST" {
		t := tunnel.NewTunnel()
		logger.Debug("remote ssh tunnel starting...")
		url, err := t.StartSSH()
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			logger.Error(err)
			resp := TextResponse{Status: "error", Response: err.Error()}
			json.NewEncoder(w).Encode(resp)
		} else {
			logger.Debug("remote ssh tunnel", url)
			resp := TextResponse{Status: "success", Response: url}
			json.NewEncoder(w).Encode(resp)
		}
	}
}

func startHTTPTunnel(w http.ResponseWriter, r *http.Request) {
	setupCorsResponse(&w, r)
	if (*r).Method == "OPTIONS" {
		return
	}
	if (*r).Method == "POST" {
		t := tunnel.NewTunnel()
		logger.Debug("http tunnel starting...")
		url, err := t.StartHTTP()
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			logger.Error(err)
			resp := TextResponse{Status: "error", Response: err.Error()}
			json.NewEncoder(w).Encode(resp)
		} else {
			logger.Debug("remote http tunnel", url)
			resp := TextResponse{Status: "success", Response: url}
			json.NewEncoder(w).Encode(resp)
		}
	}
}

func stopTunnel(w http.ResponseWriter, r *http.Request) {
	setupCorsResponse(&w, r)
	if (*r).Method == "OPTIONS" {
		return
	}
	if (*r).Method == "POST" {
		t := tunnel.NewTunnel()
		t.Stop()
		logger.Debug("remote access tunnel stopped")
		resp := TextResponse{Status: "success", Response: "Remote access tunnel stopped"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}
