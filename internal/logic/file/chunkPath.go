package file

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mzjianlu/go-backstage-template/common/constant"
	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/gokit/convert/typeconv"
	kitdir "github.com/mzjianlu/gokit/path/dir"
	kitfile "github.com/mzjianlu/gokit/path/file"
)

func chunkDir(hash string) (string, error) {
	dir, err := kitfile.RunJoin(constant.ResourcesDir, constant.ChunkTempDir, hash)
	if err != nil {
		return "", err
	}
	if err := kitdir.Ensure(dir); err != nil {
		return "", err
	}
	return dir, nil
}

func chunkPath(hash string, index int) (string, error) {
	dir, err := chunkDir(hash)
	if err != nil {
		return "", err
	}
	return kitdir.Join(dir, typeconv.FormatInt(index))
}

func listUploaded(hash string) ([]int, error) {
	dir, err := chunkDir(hash)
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
		idx := typeconv.ParseInt(name)
		if typeconv.FormatInt(idx) != name || idx < 0 {
			continue
		}
		out = append(out, idx)
	}
	return out, nil
}

func removeChunkDir(hash string) {
	dir, err := kitfile.RunJoin(constant.ResourcesDir, constant.ChunkTempDir, hash)
	if err != nil {
		return
	}
	_ = os.RemoveAll(dir)
}

func fileStorageDir(mode enum.StorageMode) (string, error) {
	dir, err := kitfile.RunJoin(constant.ResourcesDir, mode.Dir())
	if err != nil {
		return "", err
	}
	if err := kitdir.Ensure(dir); err != nil {
		return "", err
	}
	return dir, nil
}

func truncateOrigName(name string) string {
	name = filepath.Base(name)
	if name == "" || name == "." || name == ".." {
		return "file"
	}
	return name
}

func missingChunks(total int, uploaded []int) error {
	seen := make(map[int]struct{}, len(uploaded))
	for _, idx := range uploaded {
		seen[idx] = struct{}{}
	}
	for i := 0; i < total; i++ {
		if _, ok := seen[i]; !ok {
			return fmt.Errorf("分片不完整")
		}
	}
	return nil
}
