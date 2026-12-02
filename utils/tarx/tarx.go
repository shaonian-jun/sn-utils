// Package tarx 提供 tar.gz 压缩与归档文件格式识别工具。
package tarx

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sirupsen/logrus"
)

// closeWriters 依次关闭 tar.Writer、gzip.Writer 与目标文件，返回首个错误。
// 三者的 Close 都负责把缓冲区刷出，忽略错误会生成不完整却仍返回 nil 的归档；
// 即使前一步失败也必须继续关闭后续对象，避免句柄泄漏。
func closeWriters(tw *tar.Writer, gw *gzip.Writer, f *os.File) error {
	var firstErr error
	if err := tw.Close(); err != nil && firstErr == nil {
		firstErr = err
	}
	if err := gw.Close(); err != nil && firstErr == nil {
		firstErr = err
	}
	if err := f.Close(); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

// TarCompress 把 files 中的文件与目录打包为 gzip 压缩的 tar 归档 dest。
// files 中的句柄由调用方负责关闭，本函数不会关闭传入的 *os.File。
// 关闭写入器时产生的错误会一并返回，避免静默产出损坏的归档。
func TarCompress(files []*os.File, dest string) error {
	d, err := os.Create(filepath.Clean(dest))
	if err != nil {
		return err
	}
	gw := gzip.NewWriter(d)
	tw := tar.NewWriter(gw)

	var runErr error
	for _, file := range files {
		if file == nil {
			runErr = errors.New("TarCompress: 传入了 nil *os.File")
			break
		}
		if runErr = compress(file, "", tw); runErr != nil {
			break
		}
	}
	// 无论打包是否成功都必须关闭写入器，否则缓冲区不会刷出。
	if closeErr := closeWriters(tw, gw, d); closeErr != nil && runErr == nil {
		runErr = closeErr
	}
	return runErr
}

// compress 把 file 递归写入 tw，prefix 为归档内的目录前缀（统一使用 '/' 分隔）。
// 本函数不关闭调用方传入的 file，只关闭递归过程中自行打开的句柄。
func compress(file *os.File, prefix string, tw *tar.Writer) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	// 必须先检查 err 再使用 header；原实现顺序相反，出错时 header 为 nil 会 panic。
	header, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return err
	}
	name := filepath.ToSlash(filepath.Join(prefix, info.Name()))
	header.Name = name

	if info.IsDir() {
		// 显式写入目录条目，空目录才不会在归档中丢失。
		header.Name = name + "/"
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		entries, err := file.Readdir(-1)
		if err != nil {
			return err
		}
		for _, fi := range entries {
			child, err := os.Open(filepath.Join(file.Name(), fi.Name()))
			if err != nil {
				return err
			}
			err = compress(child, name, tw)
			_ = child.Close()
			if err != nil {
				return err
			}
		}
		return nil
	}

	if err := tw.WriteHeader(header); err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil // 符号链接等特殊文件不写数据体
	}
	_, err = io.Copy(tw, file)
	return err
}

// Tar 遍历 src（文件或目录）并打包为 gzip 压缩的 tar 归档 dst。
// 归档条目名统一使用 '/' 分隔，并去除盘符与绝对路径前缀。
func Tar(src, dst string) (err error) {
	logrus.Debugf("Tar src=[%s] dst=[%s]", src, dst)
	fw, err := os.Create(filepath.Clean(dst))
	if err != nil {
		return err
	}
	gw := gzip.NewWriter(fw)
	tw := tar.NewWriter(gw)

	resultErr := filepath.Walk(src, func(path string, fi os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		header, err := tar.FileInfoHeader(fi, "")
		if err != nil {
			return err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			if link, e := os.Readlink(path); e == nil {
				header.Linkname = link
			}
		}
		name := filepath.ToSlash(path)
		if volume := filepath.VolumeName(path); volume != "" {
			name = strings.TrimPrefix(name, filepath.ToSlash(volume))
		}
		header.Name = strings.TrimPrefix(name, "/")
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		fr, err := os.Open(filepath.Clean(path))
		if err != nil {
			return err
		}
		defer fr.Close() // 回调返回即关闭，不会随遍历累积
		_, err = io.Copy(tw, fr)
		return err
	})
	if closeErr := closeWriters(tw, gw, fw); closeErr != nil && resultErr == nil {
		resultErr = closeErr
	}
	return resultErr
}

// IsTarGz 依据文件名后缀判断是否为 gzip 类归档（.tar.gz / .tgz / .gz）。
// 原实现取 filepath.Ext 后再匹配 ".tar.gz"，该分支恒为 false，
// 且每次调用都重新编译一条永不匹配的正则。
func IsTarGz(filename string) bool {
	name := strings.ToLower(filepath.ToSlash(filename))
	return strings.HasSuffix(name, ".tar.gz") ||
		strings.HasSuffix(name, ".tgz") ||
		strings.HasSuffix(name, ".gz")
}

// IsValidTarGz 校验文件是否为可读取的 gzip+tar 归档。
// 仅验证首个 tar 头部，不校验归档完整性；任何读取失败一律返回 false。
func IsValidTarGz(filePath string) bool {
	file, err := os.Open(filepath.Clean(filePath))
	if err != nil {
		return false
	}
	defer file.Close()

	gzr, err := gzip.NewReader(file)
	if err != nil {
		return false
	}
	defer gzr.Close()

	if _, err = tar.NewReader(gzr).Next(); err != nil {
		return false
	}
	return true
}
