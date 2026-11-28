package selfdev

import (
	"reflect"
	"testing"
)

func TestRestartArgsResumesOnlyOnRestart(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		resume    bool
		restarted bool
		want      []string
	}{
		{name: "first start", args: nil, resume: true, restarted: false, want: nil},
		{name: "restart resumes", args: nil, resume: true, restarted: true, want: []string{"-c"}},
		{name: "restart without resume", args: nil, resume: false, restarted: true, want: nil},
		{name: "one-off run keeps its arguments", args: []string{"run", "task"}, resume: true, restarted: true, want: []string{"run", "task"}},
	}
	for _, c := range cases {
		if got := restartArgs(c.args, c.resume, c.restarted); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: restartArgs = %v, want %v", c.name, got, c.want)
		}
	}
}
