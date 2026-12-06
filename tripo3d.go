package tripo3d

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pkg/errors"
)

const baseURL = "https://openapi.tripo3d.com/v3"

// Generate 创建多视图图生3D任务，返回 task_id。
// images 固定 4 个，顺序 [front, left, back, right]，无图视角传 ""；
func Generate(images [4]string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"inputs": images,
		"model":  "v3.5-20261108",
	})
	if err != nil {
		return "", errors.WithStack(err)
	}
	req, err := http.NewRequest(http.MethodPost, baseURL+"/generation/multiview-to-model", bytes.NewReader(body))
	if err != nil {
		return "", errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return "", errors.WithStack(err)
	}

	defer func() {
		resp.Body.Close()
	}()

	var r struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			TaskID string `json:"task_id"`
		} `json:"data"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", errors.WithStack(err)
	}
	if resp.StatusCode != http.StatusOK || r.Code != 0 {
		return "", errors.Errorf("tripo: code=%d message=%s", r.Code, r.Message)
	}
	return r.Data.TaskID, nil
}

func Result(taskID string) (TaskResult, error) {
	if taskID == "" {
		return TaskResult{}, errors.Errorf("tripo: taskID 不能为空")
	}

	req, err := http.NewRequest(http.MethodGet, baseURL+"/tasks/"+taskID, nil)
	if err != nil {
		return TaskResult{}, errors.WithStack(err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return TaskResult{}, errors.WithStack(err)
	}
	defer func() {
		resp.Body.Close()
	}()

	var r struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Status       string `json:"status"`
			Progress     int64  `json:"progress"`
			ErrorMessage string `json:"error_message"`
			Output       struct {
				ModelURL         string `json:"model_url"`
				RenderedImageUrl string `json:"rendered_image_url"`
			} `json:"output"`
		} `json:"data"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return TaskResult{}, errors.WithStack(err)
	}
	if resp.StatusCode != http.StatusOK || r.Code != 0 {
		return TaskResult{}, errors.Errorf("tripo: code=%d message=%s", r.Code, r.Message)
	}
	d := r.Data
	switch d.Status {
	case "success":
		return TaskResult{Progress: d.Progress, ModelURL: d.Output.ModelURL, RenderedImageUrl: d.Output.RenderedImageUrl}, nil
	case "failed", "cancelled", "banned", "expired":
		if d.ErrorMessage != "" {
			return TaskResult{}, errors.Errorf("tripo: task %s: %s", d.Status, d.ErrorMessage)
		}
		return TaskResult{}, errors.Errorf("tripo: task %s", d.Status)
	default: // queued / running 等进行中状态
		return TaskResult{Progress: d.Progress}, nil
	}
}

// Convert 格式转化
// GLTF：Web 查看器、WebGL 引擎。
// FBX：Unreal、Unity、DCC 工具。
// USDZ：Apple AR Quick Look。
// OBJ：传统交换格式，无动画。
// STL：3D 打印，仅几何体。
// 3MF：3D 打印，支持颜色。
func Convert(taskID string, format string) (string, error) {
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
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return "", errors.WithStack(err)
	}

	defer func() {
		resp.Body.Close()
	}()

	var r struct {
		Code   int    `json:"code"`
		Status string `json:"status"`
		Data   struct {
			TaskID string `json:"task_id"`
		} `json:"data"`
		Message    string `json:"message"`
		Suggestion string `json:"suggestion"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", errors.WithStack(err)
	}

	// code == 0 才是成功；失败时带上服务端的 message/suggestion
	if resp.StatusCode != http.StatusOK || r.Code != 0 {
		return "", fmt.Errorf("tripo: 创建转换任务失败 (HTTP %d, code=%d): %s (suggestion: %s)",
			resp.StatusCode, r.Code, r.Message, r.Suggestion)
	}

	return r.Data.TaskID, nil
}

type TaskResult struct {
	Progress         int64  `json:"progress"`           // 0–100
	ModelURL         string `json:"model_url"`          // status=success 时的 GLB 下载地址
	RenderedImageUrl string `json:"rendered_image_url"` // status=success 时的 GLB 下载地址
}
