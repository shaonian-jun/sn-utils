// Package sshx 封装 SSH 客户端连接与会话管理。
package sshx

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

var (
	hostKeyMu          sync.RWMutex
	insecureSkipVerify bool

	// sessionClients 关联 Connect 返回的 session 与其底层 client，
	// 供 CloseSession 一并关闭，避免只调用 session.Close() 造成底层连接泄漏。
	sessionClients sync.Map
)

// SetInsecureSkipHostKeyCheck 显式关闭主机密钥校验。
// 默认关闭该开关，即默认使用 ~/.ssh/known_hosts 校验主机身份；
// 仅在受信任的测试环境才应设为 true。
func SetInsecureSkipHostKeyCheck(skip bool) {
	hostKeyMu.Lock()
	insecureSkipVerify = skip
	hostKeyMu.Unlock()
}

// newClientConfig 构造客户端配置。原实现 HostKeyCallback 直接返回 nil，
// 等价于跳过主机密钥校验，存在中间人攻击风险。
func newClientConfig(user, pwd string) (*ssh.ClientConfig, error) {
	hostKeyMu.RLock()
	skip := insecureSkipVerify
	hostKeyMu.RUnlock()

	var callback ssh.HostKeyCallback
	if skip {
		logrus.Warn("SSH 主机密钥校验已关闭，仅应在受信任的测试环境使用")
		callback = ssh.InsecureIgnoreHostKey()
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("获取用户主目录失败: %w", err)
		}
		path := filepath.Join(home, ".ssh", "known_hosts")
		callback, err = knownhosts.New(path)
		if err != nil {
			return nil, fmt.Errorf("加载 SSH known_hosts(%s) 失败: %w；受信任的测试环境可调用 SetInsecureSkipHostKeyCheck(true)", path, err)
		}
	}

	return &ssh.ClientConfig{
		User:            user,
		Auth:            []ssh.AuthMethod{ssh.Password(pwd)},
		Timeout:         30 * time.Second,
		HostKeyCallback: callback,
	}, nil
}

// Connect 建立 SSH 会话。
// 返回的 session 请用本包的 CloseSession 关闭，以同时释放底层 TCP 连接。
func Connect(user, pwd, host string, port int) (*ssh.Session, error) {
	config, err := newClientConfig(user, pwd)
	if err != nil {
		return nil, err
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return nil, err
	}
	session, err := client.NewSession()
	if err != nil {
		_ = client.Close()
		return nil, err
	}
	sessionClients.Store(session, client)
	return session, nil
}

// ConnectClient 建立连接并返回底层 *ssh.Client，
// 适用于需要自行管理会话与连接完整生命周期的调用方。
func ConnectClient(user, pwd, host string, port int) (*ssh.Client, error) {
	config, err := newClientConfig(user, pwd)
	if err != nil {
		return nil, err
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	return ssh.Dial("tcp", addr, config)
}

// CloseSession 同时关闭会话与其底层连接；对 ConnectClient 创建的连接请直接调用 client.Close()。
func CloseSession(session *ssh.Session) error {
	if session == nil {
		return nil
	}
	sessErr := session.Close()
	var clientErr error
	if v, ok := sessionClients.LoadAndDelete(session); ok {
		if c, ok := v.(*ssh.Client); ok && c != nil {
			clientErr = c.Close()
		}
	}
	if sessErr != nil {
		return sessErr
	}
	return clientErr
}
