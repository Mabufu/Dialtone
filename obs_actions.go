package main

import (
	"encoding/json"
	"errors"
	"strings"
)

// Action values are independent of the connection. A shared layout can
// reference names and supported commands, never credentials or a server.
type obsAction struct {
	Op         string `json:"op"`
	Scene      string `json:"scene"`
	Source     string `json:"source"`
	Input      string `json:"input"`
	Transition string `json:"transition"`
	DB         int    `json:"db"`
}

func parseOBS(value string) (obsAction, error) {
	var a obsAction
	if json.Unmarshal([]byte(value), &a) != nil {
		return a, errors.New("invalid OBS action")
	}
	switch a.Op {
	case "ToggleStream", "StartStream", "StopStream",
		"ToggleRecord", "StartRecord", "StopRecord", "ToggleRecordPause", "PauseRecord", "ResumeRecord",
		"ToggleReplayBuffer", "StartReplayBuffer", "StopReplayBuffer", "SaveReplayBuffer",
		"ToggleStudioMode", "StudioOn", "StudioOff", "TriggerStudioModeTransition":
	case "SetCurrentProgramScene", "SetCurrentPreviewScene":
		if strings.TrimSpace(a.Scene) == "" {
			return a, errors.New("choose an OBS scene")
		}
	case "SetCurrentSceneTransition":
		if strings.TrimSpace(a.Transition) == "" {
			return a, errors.New("choose an OBS transition")
		}
	case "ToggleInputMute", "MuteInput", "UnmuteInput", "AdjustVolume":
		if strings.TrimSpace(a.Input) == "" {
			return a, errors.New("choose an OBS audio input")
		}
		if a.Op == "AdjustVolume" && (a.DB == 0 || a.DB < -20 || a.DB > 20) {
			return a, errors.New("choose a volume step from 1 to 20 dB in either direction")
		}
	case "ToggleSource", "ShowSource", "HideSource":
		if strings.TrimSpace(a.Scene) == "" || strings.TrimSpace(a.Source) == "" {
			return a, errors.New("choose an OBS scene and source")
		}
	default:
		return a, errors.New("choose a supported OBS action")
	}
	return a, nil
}

func (c *obsClient) perform(value string) error {
	a, err := parseOBS(value)
	if err != nil {
		return err
	}
	if !c.state().Connected {
		return errOBSOffline
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.session
	method := a.Op
	var fields obsFields
	switch a.Op {
	case "SetCurrentProgramScene", "SetCurrentPreviewScene":
		fields = obsFields{"sceneName": a.Scene}
	case "SetCurrentSceneTransition":
		fields = obsFields{"transitionName": a.Transition}
	case "ToggleInputMute":
		fields = obsFields{"inputName": a.Input}
	case "MuteInput", "UnmuteInput":
		method = "SetInputMute"
		fields = obsFields{"inputName": a.Input, "inputMuted": a.Op == "MuteInput"}
	case "AdjustVolume":
		var level struct{ InputVolumeDb *float64 }
		fields = obsFields{"inputName": a.Input}
		if err := s.call("GetInputVolume", fields, &level); err != nil {
			return err
		}
		if level.InputVolumeDb == nil {
			return errors.New("OBS returned no volume for this input")
		}
		method = "SetInputVolume"
		fields["inputVolumeDb"] = min(26.0, max(-100.0, *level.InputVolumeDb+float64(a.DB)))
	case "ToggleStudioMode", "StudioOn", "StudioOff":
		enable := a.Op == "StudioOn"
		if a.Op == "ToggleStudioMode" {
			var mode struct{ StudioModeEnabled bool }
			if err := s.call("GetStudioModeEnabled", nil, &mode); err != nil {
				return err
			}
			enable = !mode.StudioModeEnabled
		}
		method = "SetStudioModeEnabled"
		fields = obsFields{"studioModeEnabled": enable}
	case "ToggleSource", "ShowSource", "HideSource":
		var item struct{ SceneItemId *int }
		if err := s.call("GetSceneItemId", obsFields{"sceneName": a.Scene, "sourceName": a.Source}, &item); err != nil {
			return err
		}
		if item.SceneItemId == nil {
			return errors.New("no matching OBS scene item")
		}
		fields = obsFields{"sceneName": a.Scene, "sceneItemId": *item.SceneItemId}
		enable := a.Op == "ShowSource"
		if a.Op == "ToggleSource" {
			var visible struct{ SceneItemEnabled bool }
			if err := s.call("GetSceneItemEnabled", fields, &visible); err != nil {
				return err
			}
			enable = !visible.SceneItemEnabled
		}
		method = "SetSceneItemEnabled"
		fields["sceneItemEnabled"] = enable
	}
	return s.call(method, fields, nil)
}

func (c *obsClient) choices(kind, scene string) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var method, list, key string
	var args obsFields
	switch kind {
	case "scene":
		method, list, key = "GetSceneList", "scenes", "sceneName"
	case "input":
		method, list, key = "GetInputList", "inputs", "inputName"
	case "transition":
		method, list, key = "GetSceneTransitionList", "transitions", "transitionName"
	case "source":
		if scene == "" {
			return nil, errors.New("select a scene first")
		}
		method, list, key = "GetSceneItemList", "sceneItems", "sourceName"
		args = obsFields{"sceneName": scene}
	default:
		return nil, errors.New("unknown OBS list")
	}
	var res map[string]json.RawMessage
	if err := c.session.call(method, args, &res); err != nil {
		return nil, err
	}
	var rows []map[string]any
	if json.Unmarshal(res[list], &rows) != nil {
		return nil, errors.New("invalid OBS list")
	}
	names := []string{}
	seen := map[string]bool{}
	for _, row := range rows {
		if name, ok := row[key].(string); ok && name != "" && !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
	}
	return names, nil
}
