// Package commandx 封装跨平台系统命令执行，支持超时、组合输出与模板参数。
package commandx

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

// shellCommand 按运行平台选择命令解释器。
// 原实现硬编码 /bin/bash，在 Windows 上所有命令都会因找不到解释器而失败。
func shellCommand(execCmd string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.Command("cmd.exe", "/C", execCmd)
	}
	return exec.Command("/bin/bash", "-c", execCmd)
}

// shellCommandContext 按运行平台选择带 ctx 的命令解释器。
// 供 ExecWithTimeOut 使用：超时时由 context 取消并终止子进程。
func shellCommandContext(ctx context.Context, execCmd string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.CommandContext(ctx, "cmd.exe", "/C", execCmd)
	}
	return exec.CommandContext(ctx, "/bin/bash", "-c", execCmd)
}

// Exec 执行命令并返回去除首尾空白的标准输出；输出为空时返回 nil。
func Exec(execCmd string) ([]byte, error) {
	logrus.Infof("Exec cmd is [%s]\n", execCmd)
	cmd := shellCommand(execCmd)
	bytes, err := cmd.Output()
	out := strings.TrimSpace(string(bytes))
	if len(out) == 0 {
		return nil, err
	}
	return []byte(out), err
}

// ExecWithCombinedOutput 执行命令并返回合并后的标准输出与标准错误。
func ExecWithCombinedOutput(execCmd string) ([]byte, error) {
	logrus.Infof("Exec cmd is [%s]\n", execCmd)
	return shellCommand(execCmd).CombinedOutput()
}

// ExecWithTimeOut 执行命令，超时时间为 2 秒。
// 超时时返回 context.DeadlineExceeded 而非底层 exit status，便于调用方区分超时与命令失败。
func ExecWithTimeOut(execCmd string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := shellCommandContext(ctx, execCmd).Output()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		logrus.Errorln("Command timed out")
		return out, ctx.Err()
	}
	logrus.Debugln("Output:", string(out))
	if err != nil {
		logrus.Errorln("Non-zero exit code:", err)
	}
	return out, err
}

// ExecRun 执行命令并等待结束，仅返回错误；不捕获输出。
func ExecRun(execCmd string) error {
	logrus.Infof("ExecRun cmd is [%s]\n", execCmd)
	return shellCommand(execCmd).Run()
}

// ExecRs 用可变参数填充命令模板。
// 原实现把 []string 作为单个参数传给 fmt.Sprintf，多占位符时会产生 %!s(MISSING)。
func ExecRs(command string, replaceStr ...string) ([]byte, error) {
	args := make([]any, len(replaceStr))
	for i, s := range replaceStr {
		args[i] = s
	}
	return Exec(fmt.Sprintf(command, args...))
}

// ExecCommand 执行命令并返回去除换行符的标准输出。
// 用 cmd.Output() 替代手工 StdoutPipe + ReadAll + Wait，避免管道未关闭与错误分支遗漏。
func ExecCommand(strCommand string) string {
	strCommand = strings.TrimRight(strCommand, " ")
	logrus.Infof("ExecCommand  is [%s]\n", strCommand)
	outBytes, err := shellCommand(strCommand).Output()
	if err != nil {
		logrus.Errorf("Execute [%s] failed, error:[%v]\n", strCommand, err)
		return ""
	}
	// 同时去掉 \r：Windows 的 cmd 输出为 CRLF，只替换 \n 会残留 \r。
	str := strings.NewReplacer("\r", "", "\n", "").Replace(string(outBytes))
	logrus.Infof("----------------ExecCommand   result [%s]\n", str)
	return str
}
