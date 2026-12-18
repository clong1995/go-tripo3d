package tripo3d

import (
	"encoding/json/v2"
	"io"
	"net/http"

	"github.com/pkg/errors"
)

func Task(apiKey, taskID string) (TaskResult, error) {
	var ak = ""

	if apiKey != "" {
		ak = apiKey
	} else if tripo3DApiKey != "" {
		ak = tripo3DApiKey
	}

	if ak == "" {
		return TaskResult{}, errors.New("apiKey is empty")
	}

	if taskID == "" {
		return TaskResult{}, errors.Errorf("tripo: taskID 不能为空")
	}

	req, err := http.NewRequest(http.MethodGet, baseURL+"/tasks/"+taskID, nil)
	if err != nil {
		return TaskResult{}, errors.WithStack(err)
	}
	req.Header.Set("Authorization", "Bearer "+ak)

	resp, err := client.Do(req)
	if err != nil {
		return TaskResult{}, errors.WithStack(err)
	}
	defer func() {
		resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return TaskResult{}, errors.Errorf("code=%d body=%s", resp.StatusCode, body)
	}

	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Type         string `json:"type"`
			Status       string `json:"status"`
			Progress     int64  `json:"progress"`
			ErrorMessage string `json:"error_message"`
			Output       struct {
				ModelURL          string `json:"model_url"`
				RenderedImageUrl  string `json:"rendered_image_url"`
				GeneratedImageUrl string `json:"generated_image_url"`
			} `json:"output"`
		} `json:"data"`
	}
	if err = json.UnmarshalRead(resp.Body, &res); err != nil {
		return TaskResult{}, errors.WithStack(err)
	}
	if res.Code != 0 {
		return TaskResult{}, errors.Errorf("tripo: code=%d message=%s", res.Code, res.Message)
	}
	d := res.Data
	switch d.Status {
	case "success":
		return TaskResult{
			Progress:          d.Progress,
			ModelURL:          d.Output.ModelURL,
			RenderedImageUrl:  d.Output.RenderedImageUrl,
			GeneratedImageUrl: d.Output.GeneratedImageUrl,
		}, nil
	case "failed", "cancelled", "banned", "expired":
		if d.ErrorMessage != "" {
			return TaskResult{}, errors.Errorf("tripo: task %s: %s", d.Status, d.ErrorMessage)
		}
		return TaskResult{}, errors.Errorf("tripo: task %s", d.Status)
	default: // queued / running 等进行中状态
		return TaskResult{Progress: d.Progress}, nil
	}
}

type TaskResult struct {
	Progress          int64  `json:"progress"` // 0–100
	ModelURL          string `json:"model_url"`
	RenderedImageUrl  string `json:"rendered_image_url"`
	GeneratedImageUrl string `json:"generated_image_url"`
}
