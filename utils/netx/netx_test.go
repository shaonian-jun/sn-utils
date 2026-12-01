package netx

import "testing"

func TestIsIp(t *testing.T) {
	if !IsIp("127.0.0.1") {
		t.Fatal("127.0.0.1 应被识别为 IP")
	}
	if IsIp("not-an-ip") {
		t.Fatal("非 IP 字符串不应被识别")
	}
}

func TestIsLocalIp(t *testing.T) {
	if !IsLocalIp("127.0.0.1") {
		t.Fatal("回环地址应判定为本机")
	}
}

func TestGetDomainFromUrl(t *testing.T) {
	cases := []struct{ in, want string }{
		{"https://www.example.com/a/b", "example.com"},
		{"http://example.com", "example.com"},
		{"https://sub.example.com:8080/x", "sub.example.com"},
		{"ftp://example.com", ""},
		{"", ""},
	}
	for _, c := range cases {
		if got := GetDomainFromUrl(c.in); got != c.want {
			t.Fatalf("GetDomainFromUrl(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestCheckUrlNetInvalid(t *testing.T) {
	if CheckUrlNet("://bad url") {
		t.Fatal("非法 URL 应返回 false")
	}
}

func TestContainsCIDRString(t *testing.T) {
	ok, err := ContainsCIDRString("192.168.0.0/16", "192.168.1.0/24")
	if err != nil || !ok {
		t.Fatalf("期望包含，got ok=%v err=%v", ok, err)
	}
	if _, err := ContainsCIDRString("bad-cidr", "192.168.1.0/24"); err == nil {
		t.Fatal("非法网段应返回错误")
	}
}
