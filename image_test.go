package tripo3d

import "testing"

func TestGenerateTextToImage(t *testing.T) {
	type args struct {
		apiKey         string
		model          string
		prompt         string
		negativePrompt string
		size           string
		quality        string
		background     string
		aspectRatio    string
		template       string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "TestGenerateTextToImage",
			args: args{
				apiKey:         "",
				model:          "chat_image_2.5_flare",
				prompt:         "完整全身，七头身可爱年轻男生，体态匀称纤细，肩线柔和，四肢修长。面部圆润精致，下颌流畅，杏仁形亮眼睛，琥珀棕渐变蜜糖金虹膜，瞳孔深栗色，睫毛纤长微翘，小巧挺直的圆鼻头，淡珊瑚粉过渡水蜜桃色饱满嘴唇，脸颊带着自然浅玫瑰红晕，暖象牙白细腻皮肤，浅栗棕色柔和弯眉，小巧粉润耳朵。深巧克力棕渐变焦糖栗色中短发，发梢蜂蜜金棕，发丝有光泽，刘海轻盈分开，鬓发贴脸颊，头顶有一小撮呆毛。穿着宽松奶油白粗针织毛衣，米白与淡燕麦色交织，宽松圆领；浅卡其直筒斜纹棉布工装长裤，侧边口袋带古铜色按扣；奶白色厚底帆布鞋，鞋带浅米灰，鞋底轻微做旧磨损。左手佩戴薄荷绿、淡鹅黄、柔粉色三股棉细手绳。身体四分之三侧对镜头，重心在右腿，左脚轻点地面，右手插裤袋，左手抬到胸前轻捏袖口，头微微向左倾斜，温柔羞涩浅笑，露出小小的虎牙，眼神看向镜头。暖调柔和均匀布光，主光左上 45 度，干净产品摄影，无背景，色调温暖明快，饱和度适中，对比柔和，精致手办实拍质感，单个人物，一体完整，没有断开碎片",
				negativePrompt: "",
				size:           "2048x2048",
				quality:        "medium",
				background:     "transparent",
				aspectRatio:    "",
				template:       "",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateTextToImage(tt.args.apiKey, tt.args.model, tt.args.prompt, tt.args.negativePrompt, tt.args.size, tt.args.quality, tt.args.background, tt.args.aspectRatio, tt.args.template)
			if err != nil {
				t.Errorf("GenerateTextToImage() error = %v", err)
				return
			}
			t.Logf("GenerateTextToImage() got = %v", got)
		})
	}
}

func TestGenerateImageToImage(t *testing.T) {
	type args struct {
		apiKey         string
		model          string
		input          string
		inputs         []string
		prompt         string
		negativePrompt string
		size           string
		quality        string
		background     string
		aspectRatio    string
		template       string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "GenerateImageToImage",
			args: args{
				apiKey:         "",
				model:          "chat_image_2.5_flare",
				input:          "https://openapi.cdn.tripo3d.com/tcli_a25e83b40e954c4bb7b739f97251e378/20261218/5811ec64-292b-4c96-9614-73ecae36065e/generated_image.png?auth_key=1797669267-rbcxzcot-0-263705f18b0dfafdfaf16713a79a7d11",
				inputs:         nil,
				prompt:         "从场景后面观察同一场景。",
				negativePrompt: "",
				size:           "2048x2048",
				quality:        "",
				background:     "transparent",
				aspectRatio:    "",
				template:       "",
			},
		}, {
			name: "GenerateImageToImage",
			args: args{
				apiKey: "",
				model:  "chat_image_2.5_flare ",
				input:  "",
				inputs: []string{
					"https://partner-storage.oss-cn-beijing.aliyuncs.com/t2.png",
					"https://partner-storage.oss-cn-beijing.aliyuncs.com/t1.png",
				},
				//prompt:         "image[1]中的女孩穿上image[2]中的红色连衣裙",
				prompt:         "图片1中的女孩穿上图2中的红色连衣裙",
				negativePrompt: "",
				size:           "2048x2048",
				quality:        "",
				background:     "",
				aspectRatio:    "",
				template:       "",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateImageToImage(tt.args.apiKey, tt.args.model, tt.args.input, tt.args.inputs, tt.args.prompt, tt.args.negativePrompt, tt.args.size, tt.args.quality, tt.args.background, tt.args.aspectRatio, tt.args.template)
			if err != nil {
				t.Errorf("GenerateImageToImage() error = %v", err)
				return
			}
			t.Logf("GenerateImageToImage() got = %v", got)
		})
	}
}
