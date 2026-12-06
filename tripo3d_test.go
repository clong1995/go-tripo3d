package tripo3d

import (
	"testing"
)

func TestGenerate(t *testing.T) {
	type args struct {
		images [4]string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "generate",
			args: args{images: [4]string{
				"https://stty-yun.oss-cn-beijing.aliyuncs.com/image/f.png",
				"https://stty-yun.oss-cn-beijing.aliyuncs.com/image/l.png",
				"https://stty-yun.oss-cn-beijing.aliyuncs.com/image/b.png",
				"https://stty-yun.oss-cn-beijing.aliyuncs.com/image/r.png",
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Generate(tt.args.images)
			if (err != nil) != tt.wantErr {
				t.Errorf("Generate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			t.Logf("Generate() got = %v", got) //b5079d3e-95b5-4693-b63d-fd0471ce0c6c
		})
	}
}

func TestResult(t *testing.T) {
	type args struct {
		taskID string
	}
	tests := []struct {
		name    string
		args    args
		want    TaskResult
		wantErr bool
	}{
		{
			name: "Result",
			args: args{taskID: "b5079d3e-95b5-4693-b63d-fd0471ce0c6c"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Result(tt.args.taskID)
			if (err != nil) != tt.wantErr {
				t.Errorf("Result() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			t.Logf("Result() got = %v", got)
		})
	}
}

func TestConvert(t *testing.T) {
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
			got, err := Convert(tt.args.taskID, tt.args.format)
			if (err != nil) != tt.wantErr {
				t.Errorf("Convert() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			t.Logf("Convert() got = %v", got)
		})
	}
}
