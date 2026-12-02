// Package randomx 提供密码学安全随机数与雪花算法 ID 生成器。
package randomx

import (
	"crypto/rand"
	"errors"
	"math/big"
	"sync"
	"time"

	"github.com/shaonian-jun/sn-utils/utils/base64x"
	"github.com/sirupsen/logrus"
)

// GetRandomStr 生成随机数
func GetRandomStr() string {
	return GetRandom(32)
}

// GetRandomBoth 获取随机数  数字和文字
func GetRandomBoth(n int) []byte {
	const charset = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	result := make([]byte, n)
	for i := 0; i < n; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			panic(err)
		}
		result[i] = charset[num.Int64()]
	}
	return result
}

// GenRandom 获取随机数、数字和文字
func GenRandom(length int) string {
	randomBytes := GetRandomBoth(length)
	return base64x.Base64Encode(randomBytes)
}

// GetRandomNum 获取随机数  纯数字
func GetRandomNum(n int) []byte {
	const charset = "0123456789"
	result := make([]byte, n)
	for i := 0; i < n; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			panic(err)
		}
		result[i] = charset[num.Int64()]
	}
	return result
}

// RandomInt 生成 [min, max] 区间内的随机数。
// 原实现用 max-min+1 直接构造 int64，在负数区间或极大区间会溢出/产生非正的
// big.Int 上界，且忽略 rand.Int 的错误后对 nil *big.Int 调用 Int64() 会 panic。
func RandomInt(min, max int64) int64 {
	if min > max {
		logrus.Errorf("the min is greater than max!")
		return 0
	}
	span := new(big.Int).Sub(big.NewInt(max), big.NewInt(min))
	span.Add(span, big.NewInt(1))
	result, err := rand.Int(rand.Reader, span)
	if err != nil {
		logrus.Errorf("crypto/rand unavailable: %v", err)
		return min
	}
	return min + result.Int64()
}

// GetRandom 获取随机数  数字和文字
func GetRandom(n int) string {
	return string(GetRandomNum(n))
}

const (
	workerBits  uint8 = 10                      //机器码位数
	numberBits  uint8 = 12                      //序列号位数
	workerMax   int64 = -1 ^ (-1 << workerBits) //机器码最大值（即1023）
	numberMax   int64 = -1 ^ (-1 << numberBits) //序列号最大值（即4095）
	timeShift   uint8 = workerBits + numberBits //时间戳偏移量
	workerShift uint8 = numberBits              //机器码偏移量
	epoch       int64 = 1656856144640           //起始常量时间戳（毫秒）,此处选取的时间是2022-07-03 21:49:04
)

// Worker 是雪花算法 ID 生成器，内部用互斥锁保证并发安全。
type Worker struct {
	mu        sync.Mutex
	timeStamp int64
	workerId  int64
	number    int64
}

// NewWorker 创建工作节点 ID 生成器；workerId 需在 0-1023 范围内。
func NewWorker(workerId int64) (*Worker, error) {
	if workerId < 0 || workerId > workerMax {
		return nil, errors.New("WorkerId超过了限制")
	}
	return &Worker{
		timeStamp: 0,
		workerId:  workerId,
		number:    0,
	}, nil
}

// NextId 生成下一个递增 ID；序列号耗尽时等待下一毫秒，时钟回拨时等待追平。
func (w *Worker) NextId() int64 {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := time.Now().UnixMilli()
	// 时钟回拨时等待追平上次时间戳，避免生成重复 ID。
	for now < w.timeStamp {
		now = time.Now().UnixMilli()
	}

	if w.timeStamp == now {
		w.number++
		if w.number > numberMax {
			// 序列号耗尽：等到下一毫秒，并同步重置时间戳与序列号。
			// 原实现只更新局部 now、不重置 w.number / w.timeStamp，
			// 会导致序列号溢出到 workerId 位并产生重复 ID。
			for now <= w.timeStamp {
				now = time.Now().UnixMilli()
			}
			w.timeStamp = now
			w.number = 0
		}
	} else {
		w.timeStamp = now
		w.number = 0
	}

	return (now-epoch)<<timeShift | (w.workerId << workerShift) | w.number
}
