package tripo3d

import (
	"testing"
)

func TestTask(t *testing.T) {
	type args struct {
		apiKey string
		taskID string
	}
	tests := []struct {
		name    string
		args    args
		want    TaskResult
		wantErr bool
	}{
		{
			name: "Task",
			args: args{
				apiKey: "",
				taskID: "1b435b03-55be-4004-ab36-0655b235e0d2",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Task(tt.args.apiKey, tt.args.taskID)
			if (err != nil) != tt.wantErr {
				t.Errorf("Task() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			t.Logf("Task() got = %v", got)
		})
	}
}
