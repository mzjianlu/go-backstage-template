package utils

import (
	"os"
	"strconv"
	"strings"

	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
	kitdir "github.com/mzjianlu/gokit/path/dir"
	kitfile "github.com/mzjianlu/gokit/path/file"
)

// ChunkDir 返回分片临时目录，不存在时创建。路径是运行目录下的 resources/temp/chunk/<hash>。
func ChunkDir(hash string) (string, error) {
	dir, err := kitfile.RunJoin(constant.ResourcesDir, constant.ChunkTempDir, hash)
	if err != nil {
		return "", err
	}
	if err := kitdir.Ensure(dir); err != nil {
		return "", err
	}
	return dir, nil
}

// ChunkPath 返回某个分片文件的路径，并确保临时目录存在。
func ChunkPath(hash string, index int) (string, error) {
	dir, err := ChunkDir(hash)
	if err != nil {
		return "", err
	}
	return kitdir.Join(dir, strconv.Itoa(index))
}

// ListUploaded 读取临时目录里已上传的分片序号。目录不存在时返回空切片。
func ListUploaded(hash string) ([]int, error) {
	dir, err := ChunkDir(hash)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []int{}, nil
		}
		return nil, err
	}
	out := make([]int, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.ContainsAny(name, `/\`) {
			continue
		}
		idx, err := strconv.Atoi(name)
		if err != nil || strconv.Itoa(idx) != name || idx < 0 {
			continue
		}
		out = append(out, idx)
	}
	return out, nil
}

// RemoveChunkDir 删除一次分片上传的临时目录。路径无法定位时不返回错误。
func RemoveChunkDir(hash string) {
	dir, err := kitfile.RunJoin(constant.ResourcesDir, constant.ChunkTempDir, hash)
	if err != nil {
		return
	}
	_ = os.RemoveAll(dir)
}
