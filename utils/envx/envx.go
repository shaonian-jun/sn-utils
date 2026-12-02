// Package envx 基于 .env 文件读写本地环境变量配置。
package envx

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

// filename 必须与 godotenv.Read 的默认文件名一致。
// 原值为 ".Env"，在区分大小写的文件系统上写入后无法被读取。
const filename = ".env"

// readEnv 读取配置文件：文件不存在按空配置处理；其它读取错误必须向上返回，
// 否则后续写入会用空内容覆盖已有配置文件，造成配置丢失。
func readEnv() (map[string]string, error) {
	mbp, err := godotenv.Read(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]string), nil
		}
		return nil, err
	}
	return mbp, nil
}

// Environ 读取 .env 中的全部键值；文件不存在时返回空 map，读取失败时返回 nil。
func Environ() (envMap map[string]string) {
	mbp, err := readEnv()
	if err != nil {
		logrus.Error(err)
		return nil
	}
	return mbp
}

// SetEnvMap 批量合并写入 .env，同名键覆盖，其余键保留。
func SetEnvMap(envMap map[string]string) error {
	mbp, err := readEnv()
	if err != nil {
		logrus.Error(err)
		return err
	}
	resMap := make(map[string]string, len(mbp)+len(envMap))
	for key, value := range mbp {
		resMap[key] = value
	}
	for key, value := range envMap {
		resMap[key] = value
	}
	if err = godotenv.Write(resMap, filename); err != nil {
		logrus.Error(err)
		return err
	}
	return nil
}

// SetEnv 写入单个键值；写入失败只记录日志（函数无返回值）。
func SetEnv(key, value string) {
	// 保留原有返回值签名，写入失败统一通过日志记录。
	if err := SetEnvMap(map[string]string{key: value}); err != nil {
		logrus.Error(err)
	}
}

// Clear 从 .env 中删除指定键并回写文件。
func Clear(envKey string) error {
	mbp, err := readEnv()
	if err != nil {
		logrus.Error(err)
		return err
	}
	delete(mbp, envKey)
	if err = godotenv.Write(mbp, filename); err != nil {
		logrus.Error(err)
		return err
	}
	return nil
}

// GetEnv 读取指定键的值；键不存在时返回空字符串。
func GetEnv(envKey string) string {
	// 对 nil map 取索引是安全的，无需遍历。
	return Environ()[envKey]
}
