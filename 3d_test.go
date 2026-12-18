package tripo3d

import (
	"testing"
)

func TestGenerateImageTo3D(t *testing.T) {
	type args struct { //
		apiKey string
		model  string
		inputs [4]string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "generate",
			args: args{
				apiKey: "",
				model:  "v3.5-20261108",
				inputs: [4]string{
					"https://stty-yun.oss-cn-beijing.aliyuncs.com/image/f.png",
					"https://stty-yun.oss-cn-beijing.aliyuncs.com/image/l.png",
					"https://stty-yun.oss-cn-beijing.aliyuncs.com/image/b.png",
					"https://stty-yun.oss-cn-beijing.aliyuncs.com/image/r.png",
				}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateImageTo3D(tt.args.apiKey, tt.args.model, tt.args.inputs)
			if (err != nil) != tt.wantErr {
				t.Errorf("TestGenerateImageTo3D() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			t.Logf("TestGenerateImageTo3D() got = %v", got) //b5079d3e-95b5-4693-b63d-fd0471ce0c6c
		})
	}
}

func TestConvert3D(t *testing.T) {
	type args struct {
		taskID string
		format string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "Convert",
			args: args{
				taskID: "b5079d3e-95b5-4693-b63d-fd0471ce0c6c",
				format: "3MF",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Convert3D("", tt.args.taskID, tt.args.format)
			if (err != nil) != tt.wantErr {
				t.Errorf("Convert3D() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			t.Logf("Convert3D() got = %v", got)
		})
	}
}
