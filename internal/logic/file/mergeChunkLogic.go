package file

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mzjianlu/go-backstage-template/common/constant"
	"github.com/mzjianlu/go-backstage-template/common/enum"
	"github.com/mzjianlu/go-backstage-template/internal/dto"
	"github.com/mzjianlu/go-backstage-template/internal/model"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	reqfile "github.com/mzjianlu/go-backstage-template/internal/types/req/file"
	"github.com/mzjianlu/go-backstage-template/internal/utils"
	database "github.com/mzjianlu/go-databasts/ent_database"
	"github.com/mzjianlu/gokit/convert/typeconv"
	kitdir "github.com/mzjianlu/gokit/path/dir"
	"github.com/mzjianlu/gokit/path/file"
	"github.com/mzjianlu/tangyuan/core/httpx"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// MergeChunkLogic 合并切片。
type MergeChunkLogic struct {
	c     httpx.Context
	svctx *svc.ServiceContext
}

// NewMergeChunkLogic 创建合并切片逻辑。
func NewMergeChunkLogic(c httpx.Context, svctx *svc.ServiceContext) *MergeChunkLogic {
	return &MergeChunkLogic{c: c, svctx: svctx}
}

// MergeChunk 按序合并分片、落盘并写入文件记录。
func (l *MergeChunkLogic) MergeChunk(r *reqfile.ChunkMergeRequest) (*dto.FileDto, error) {
	operatorID := utils.UserIDInt64(l.c)
	if operatorID == 0 {
		return nil, fmt.Errorf("未登录")
	}

	uploaded, err := utils.ListUploaded(r.Hash)
	if err != nil {
		logz.Error("读取已上传分片失败", logz.Err(err))
		return nil, fmt.Errorf("合并分片失败")
	}
	if err = l.missingChunks(r.Total, uploaded); err != nil {
		return nil, err
	}

	orig := l.truncateOrigName(r.OrigName)
	ext := file.Ext(orig)
	name, err := uniqueFileName(orig)
	if err != nil {
		logz.Error("生成文件名失败", logz.Err(err))
		return nil, fmt.Errorf("合并分片失败")
	}

	dir, err := l.fileStorageDir(r.Mode)
	if err != nil {
		logz.Error("创建文件目录失败", logz.Err(err))
		return nil, fmt.Errorf("合并分片失败")
	}
	dst, err := kitdir.Join(dir, name)
	if err != nil {
		logz.Error("定位目标文件失败", logz.Err(err))
		return nil, fmt.Errorf("合并分片失败")
	}

	out, err := os.Create(dst)
	if err != nil {
		logz.Error("创建目标文件失败", logz.Err(err))
		return nil, fmt.Errorf("合并分片失败")
	}

	var written int64
	mergeErr := func() error {
		defer out.Close()
		for i := 0; i < r.Total; i++ {
			part, err := utils.ChunkPath(r.Hash, i)
			if err != nil {
				return err
			}
			in, err := os.Open(part)
			if err != nil {
				return err
			}
			n, copyErr := io.Copy(out, in)
			_ = in.Close()
			if copyErr != nil {
				return copyErr
			}
			written += n
		}
		return nil
	}()
	if mergeErr != nil {
		_ = os.Remove(dst)
		logz.Error("合并分片写入失败", logz.Err(mergeErr))
		return nil, fmt.Errorf("合并分片失败")
	}
	if written != r.Size {
		_ = os.Remove(dst)
		return nil, fmt.Errorf("合并后文件大小不匹配")
	}

	root, err := file.RunDir()
	if err != nil {
		_ = os.Remove(dst)
		logz.Error("定位运行目录失败", logz.Err(err))
		return nil, fmt.Errorf("合并分片失败")
	}
	rel, err := file.Rel(root, dst)
	if err != nil {
		_ = os.Remove(dst)
		logz.Error("计算相对路径失败", logz.Err(err))
		return nil, fmt.Errorf("合并分片失败")
	}

	fileID := l.svctx.Snowflake.NextID()
	ctx := l.c.Request.Context()
	fileURL := fmt.Sprintf("/file/%d/%s", r.Mode, name)
	err = database.Transaction(ctx, l.svctx.DB.Client, func(tx *model.Tx) error {
		if err := l.svctx.Dao.File.Create(ctx, tx, &model.File{
			ID:         fileID,
			OperatorID: operatorID,
			Type:       enum.UploadTypeLocal,
			Name:       name,
			OrigName:   orig,
			Path:       filepath.ToSlash(rel),
			Size:       written,
			Ext:        ext,
		}); err != nil {
			return err
		}
		if r.Mode != enum.StorageModeAvatar {
			return nil
		}
		return l.svctx.Dao.User.UpdateAvatar(ctx, tx, operatorID, fileURL)
	})
	if err != nil {
		_ = os.Remove(dst)
		logz.Error("写入文件记录失败", logz.Err(err))
		return nil, fmt.Errorf("合并分片失败")
	}
	if r.Mode == enum.StorageModeAvatar {
		if _, err = l.svctx.Dao.User.DelCacheByID(ctx, operatorID); err != nil {
			logz.Error("清理用户缓存失败", logz.Err(err))
			return nil, fmt.Errorf("合并分片失败")
		}
	}

	utils.RemoveChunkDir(r.Hash)
	return &dto.FileDto{
		ID:       typeconv.FormatInt64(fileID),
		Name:     name,
		OrigName: orig,
		Mode:     int8(r.Mode),
		Path:     filepath.ToSlash(rel),
		Size:     written,
		Ext:      ext,
	}, nil
}

func (l *MergeChunkLogic) fileStorageDir(mode enum.StorageMode) (string, error) {
	dir, err := file.RunJoin(constant.ResourcesDir, mode.Dir())
	if err != nil {
		return "", err
	}
	if err := kitdir.Ensure(dir); err != nil {
		return "", err
	}
	return dir, nil
}

func (l *MergeChunkLogic) truncateOrigName(name string) string {
	name = filepath.Base(name)
	if name == "" || name == "." || name == ".." {
		return "file"
	}
	return name
}

func (l *MergeChunkLogic) missingChunks(total int, uploaded []int) error {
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

func uniqueFileName(orig string) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]) + file.Ext(orig), nil
}
