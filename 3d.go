package tripo3d

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"

	"github.com/pkg/errors"
)

// GenerateImageTo3D 创建多视图图生3D任务，返回 task_id。
// images 固定 4 个，顺序 [front, left, back, right]，无图视角传 ""；
func GenerateImageTo3D(apiKey, model string, inputs [4]string) (string, error) {
	var ak = ""

	if apiKey != "" {
		ak = apiKey
	} else if tripo3DApiKey != "" {
		ak = tripo3DApiKey
	}

	if ak == "" {
		return "", errors.New("apiKey is empty")
	}

	if model == "" {
		return "", errors.New("model is empty")
	}

	data, err := json.Marshal(struct {
		Model           string    `json:"model"`
		Inputs          [4]string `json:"inputs"`
		TextureQuality  string    `json:"texture_quality"`
		GeometryQuality string    `json:"geometry_quality"`
	}{
		Model:           model,
		Inputs:          inputs,
		TextureQuality:  "detailed",
		GeometryQuality: "detailed",
	})
	if err != nil {
		return "", errors.WithStack(err)
	}
	req, err := http.NewRequest(http.MethodPost, baseURL+"/generation/multiview-to-model", bytes.NewReader(data))
	if err != nil {
		return "", errors.WithStack(err)
	}
	req.Header.Set("Authorization", "Bearer "+ak)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", errors.WithStack(err)
	}

	defer func() {
		resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", errors.Errorf("code=%d body=%s", resp.StatusCode, body)
	}

	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			TaskID string `json:"task_id"`
		} `json:"data"`
	}

	if err = json.UnmarshalRead(resp.Body, &res); err != nil {
		return "", errors.WithStack(err)
	}

	if res.Code != 0 {
		return "", errors.Errorf("tripo: code=%d message=%s", res.Code, res.Message)
	}
	return res.Data.TaskID, nil
}

// Convert3D 格式转化
// GLTF：Web 查看器、WebGL 引擎。
// FBX：Unreal、Unity、DCC 工具。
// USDZ：Apple AR Quick Look。
// OBJ：传统交换格式，无动画。
// STL：3D 打印，仅几何体。
// 3MF：3D 打印，支持颜色。
func Convert3D(apiKey, taskID string, format string) (string, error) {
	var ak = ""

	if apiKey != "" {
		ak = apiKey
	} else if tripo3DApiKey != "" {
		ak = tripo3DApiKey
	}

	if ak == "" {
		return "", errors.New("apiKey is empty")
	}

	if taskID == "" {
		return "", fmt.Errorf("tripo: taskID 不能为空")
	}

	// input 直接传原任务 ID；format 指定 3MF（带颜色的 3D 打印格式）
	payload, err := json.Marshal(map[string]any{
		"input":  taskID,
		"format": format,
	})
	if err != nil {
		return "", errors.WithStack(err)
	}

	req, err := http.NewRequest(http.MethodPost, baseURL+"/models/convert", bytes.NewReader(payload))
	if err != nil {
		return "", errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+ak)

	resp, err := client.Do(req)
	if err != nil {
		return "", errors.WithStack(err)
	}

	defer func() {
		resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", errors.Errorf("code=%d body=%s", resp.StatusCode, body)
	}

	var res struct {
		Code   int    `json:"code"`
		Status string `json:"status"`
		Data   struct {
			TaskID string `json:"task_id"`
		} `json:"data"`
		Message    string `json:"message"`
		Suggestion string `json:"suggestion"`
	}
	if err = json.UnmarshalRead(resp.Body, &res); err != nil {
		return "", errors.WithStack(err)
	}

	// code == 0 才是成功；失败时带上服务端的 message/suggestion

	if res.Code != 0 {
		return "", errors.Errorf("tripo: code=%d message=%s", res.Code, res.Message)
	}

	return res.Data.TaskID, nil
}
