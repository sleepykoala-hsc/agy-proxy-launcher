package launcher

import (
	"runtime"
	"testing"
)

func TestBuildArgsAddsDebugPort(t *testing.T) {
	args := buildArgs("http://127.0.0.1:10909", nil)

	want := []string{
		"--proxy-server=http://127.0.0.1:10909",
		"--remote-debugging-port=0",
	}
	for _, w := range want {
		if !contains(args, w) {
			t.Fatalf("args 缺少 %q: %v", w, args)
		}
	}
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		return
	}
	if !contains(args, "--proxy-bypass-list=localhost;127.0.0.1;[::1]") {
		t.Fatalf("args 缺少 bypass 列表: %v", args)
	}
}

func TestBuildArgsAllowsOverride(t *testing.T) {
	args := buildArgs("http://127.0.0.1:10909", []string{"--remote-debugging-port=9222", "--foo"})

	if contains(args, "--remote-debugging-port=0") {
		t.Fatalf("用户已指定调试端口时不应再追加默认值: %v", args)
	}
	if n := count(args, "--remote-debugging-port=9222"); n != 1 {
		t.Fatalf("期望恰有一次远程调试参数，实际 %d: %v", n, args)
	}
	if args[len(args)-2] != "--remote-debugging-port=9222" || args[len(args)-1] != "--foo" {
		t.Fatalf("用户参数应排在最后: %v", args)
	}
}

func TestHasFlag(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{nil, false},
		{[]string{"--remote-debugging-port"}, true},
		{[]string{"--remote-debugging-port=0"}, true},
		{[]string{"--remote-debugging-portx=0"}, false},
	}
	for _, c := range cases {
		if got := hasFlag(c.args, "--remote-debugging-port"); got != c.want {
			t.Fatalf("hasFlag(%v) = %v, want %v", c.args, got, c.want)
		}
	}
}

func contains(args []string, want string) bool { return count(args, want) > 0 }

func count(args []string, want string) int {
	n := 0
	for _, a := range args {
		if a == want {
			n++
		}
	}
	return n
}
