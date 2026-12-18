package tripo3d

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"

	"github.com/pkg/errors"
)

/*
GenerateTextToImage 文生图片
model:

	seedream_v5 — 最新质量，提示词遵循更强。
	seedream_v4 — 默认均衡模型。
	banana — 快速生成。
	banana_pro — 更高质量。
	banana2 — 最新快速选项。
	chat_image_2 — 最新，质量最佳。
	chat_image_2.5_flare — 2.5 系列速度档，质量对标 chat_image_2，明显更快。
	chat_image_2.5_sunburst — 2.5 系列精修档，编辑时对画面其余部分的保真度最好。

prompt:

	不超过 300 个中文字符或 600 个英文单词。将最重要的元素放在前面。

negativePrompt:

	反向提示词。

size:

	seedream_v5: 分辨率档位：2K / 3K。在 prompt 里描述宽高比/形状，由模型决定具体尺寸。精确像素：宽x高（默认 2048x2048）。总像素 3.69–10.40 MP，宽高比 [1:16, 16:1]。
	seedream_v4: 分辨率档位：2K / 4K。在 prompt 里描述宽高比/形状，由模型决定具体尺寸。精确像素：宽x高（默认 2048x2048）。总像素约 3.69–16.78 MP（最小约 3.69 MP），宽高比 [1:16, 16:1]。
	banana：仅固定像素 —— 1024x1024、832x1248、1248x832、864x1184、1184x864、896x1152、1152x896、768x1344、1344x768、1536x672。不传时默认 2048x2048（=2K）。
	banana_pro：语义关键字 1K / 2K / 4K，或精确像素 宽x高。默认 2K（2048x2048）。
	banana2：仅语义关键字 0.5K / 1K / 2K / 4K（0.5K 仅 banana2 支持）。默认 2K。

	chat_image_1 / chat_image_1.5：固定尺寸 1024x1024、1024x1536、1536x1024、auto。默认 auto。
	chat_image_2、chat_image_2.5_flare、chat_image_2.5_sunburst：预设 1024x1024、1536x1024、1024x1536、2048x2048、2048x1152、3840x2160、2160x3840、auto。默认 2048x2048。
	同时支持自定义 宽x高，需同时满足四条：单边不超过 3840px；两边均为 16 的倍数；长边不超过短边的 3 倍；总像素在 655360 与 8294400 之间。例如 1536x864 可用，而 1080x1920 会被拒绝（1080 不是 16 的倍数），改用 1088x1920。

quality:

	渲染质量档位。仅 chat_image_2、chat_image_2.5_flare、chat_image_2.5_sunburst 支持该参数，其它模型传入会直接报错。
	chat_image_2 — low、medium、high。
	chat_image_2.5_flare / chat_image_2.5_sunburst — low、medium、high、xhigh、max。
	不传等同于 low。本接口不支持 auto —— 计价需要在请求前就确定档位。
	high、xhigh、max 会消耗更多积分且耗时明显增加；low 与 medium 按基础价计费。

background:

	背景处理方式。仅 chat_image_2.5_flare 与 chat_image_2.5_sunburst 支持，取值为 auto、opaque、transparent 之一。
	不传则由模型自行决定。其它模型传入会被忽略而非报错，请求照常成功，但背景仍由模型决定。
	transparent 必须搭配 output_format=png。JPEG 不支持 alpha 通道，两者同时传入会直接报错，而不是悄悄把透明背景压平。

aspect_ratio:

	banana / banana_pro：1:1、2:3、3:2、3:4、4:3、4:5、5:4、9:16、16:9、21:9。
	banana2 额外支持 1:8、1:4、4:1、8:1。
	仅 banana 系列支持此字段；seedream / chat_image 按 size 出图，请改用 size 参数。

template:

	asset_extraction：从场景中提取主体。
	character_completion：补全不完整的角色。
	t_pose：生成 T-pose 姿态的角色。
	variants：生成设计变体。
	figure：生成全身人物
*/
func GenerateTextToImage(apiKey, model, prompt, negativePrompt, size, quality, background, aspectRatio, template string) (string, error) {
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
	if prompt == "" {
		return "", errors.New("prompt is empty")
	}
	if negativePrompt != "" {
		prompt += fmt.Sprintf(`
 --no %s
`, negativePrompt)
	}
	if quality == "" {
		return "", errors.New("quality is empty")
	}
	type request struct {
		Model        string `json:"model"`
		Prompt       string `json:"prompt"`
		Size         string `json:"size"`
		Quality      string `json:"quality"`
		Background   string `json:"background,omitempty"`
		AspectRatio  string `json:"aspect_ratio,omitempty"`
		OutputFormat string `json:"output_format"`
		Watermark    bool   `json:"watermark"`
		Template     string `json:"template,omitempty"`
	}

	data, err := json.Marshal(request{
		Model:        model,
		Prompt:       prompt,
		Size:         size,
		Quality:      quality,
		Background:   background,
		AspectRatio:  aspectRatio,
		OutputFormat: "png",
		Watermark:    false,
		Template:     template,
	})
	if err != nil {
		return "", errors.WithStack(err)
	}

	req, err := http.NewRequest(http.MethodPost, baseURL+"/generation/text-to-image", bytes.NewReader(data))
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

/*
GenerateImageToImage
input:

	主要参考图片。接受公开 URL、file_token 或 task_id。传入 task_id 时，源任务须处于 7 天资产保留期内，已过期返回 400 / 2006。

inputs:

	多张参考图片。每项接受公开 URL 或 file_token（图像任务 task_id 仅支持单图 input，不支持在 inputs 数组中传入）
	最多：4 张（seedream），10 张（banana），16 张（chat_image）
	引用方式：image[1]、image[2] 等。

input 和 inputs 必须有一个
*/
func GenerateImageToImage(apiKey, model, input string, inputs []string, prompt, negativePrompt, size, quality, background, aspectRatio, template string) (string, error) {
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

	if input == "" && len(inputs) == 0 {
		return "", errors.New("input or inputs is empty")
	}

	if prompt == "" {
		return "", errors.New("prompt is empty")
	}
	if negativePrompt != "" {
		prompt += fmt.Sprintf(`
 --no %s
`, negativePrompt)
	}
	type request struct {
		Model        string   `json:"model"`
		Input        string   `json:"input,omitempty"`
		Inputs       []string `json:"inputs,omitempty"`
		Prompt       string   `json:"prompt"`
		Size         string   `json:"size"`
		Quality      string   `json:"quality,omitempty"`
		Background   string   `json:"background,omitempty"`
		AspectRatio  string   `json:"aspect_ratio,omitempty"`
		OutputFormat string   `json:"output_format"`
		Watermark    bool     `json:"watermark"`
		Template     string   `json:"template,omitempty"`
	}

	data, err := json.Marshal(request{
		Model:        model,
		Input:        input,
		Inputs:       inputs,
		Prompt:       prompt,
		Size:         size,
		Quality:      quality,
		Background:   background,
		AspectRatio:  aspectRatio,
		OutputFormat: "png",
		Watermark:    false,
		Template:     template,
	})
	if err != nil {
		return "", errors.WithStack(err)
	}

	req, err := http.NewRequest(http.MethodPost, baseURL+"/generation/image-to-image", bytes.NewReader(data))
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
