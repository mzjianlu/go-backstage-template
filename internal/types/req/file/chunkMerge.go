package file

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/gokit/validate/ozzorules"
)

// ChunkMergeRequest 合并切片。
type ChunkMergeRequest struct {
	Hash     string          `json:"hash"`
	OrigName string          `json:"orig_name"`
	Size     int64           `json:"size"`
	Total    int             `json:"total"`
	Type     enum.UploadType `json:"type"`
}

// Validate 校验合并切片请求。
func (r ChunkMergeRequest) Validate() error {
	if err := validation.Validate(r.Hash, validation.Required.Error("文件哈希不能为空"), validation.Match(ozzorules.ChunkHashPattern).Error("文件哈希不合法")); err != nil {
		return err
	}
	if err := validation.Validate(r.OrigName, validation.Required.Error("文件名不能为空"), validation.Length(1, constant.MaxOrigNameLen).Error("文件名过长")); err != nil {
		return err
	}
	if err := validation.Validate(r.Size, validation.Required.Error("文件大小不合法"), validation.Min(int64(1)).Error("文件大小不合法")); err != nil {
		return err
	}
	if err := validation.Validate(r.Total, validation.Required.Error("分片数量不合法"), validation.Min(1).Error("分片数量不合法"), validation.Max(constant.MaxChunkCount).Error("分片数量不合法")); err != nil {
		return err
	}
	return validation.Validate(r.Type, validation.Required.Error("上传类型不合法"), validation.In(enum.UploadTypeLocal).Error("上传类型不合法"))
}
