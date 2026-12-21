package file

import (
	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
	"github.com/mzjianlu/go-backstage-template/internal/common/enum"
	"github.com/mzjianlu/gokit/validate"
	"github.com/mzjianlu/gokit/validate/rules"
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
	if err := validate.Validate(r.Hash, rules.Required("文件哈希不能为空"), rules.Match(rules.ChunkHashPattern, "文件哈希不合法")); err != nil {
		return err
	}
	if err := validate.Validate(r.OrigName, rules.Required("文件名不能为空"), rules.Length(1, constant.MaxOrigNameLen, "文件名过长")); err != nil {
		return err
	}
	if err := validate.Validate(r.Size, rules.Required("文件大小不合法"), rules.Min(int64(1), "文件大小不合法")); err != nil {
		return err
	}
	if err := validate.Validate(r.Total, rules.Required("分片数量不合法"), rules.Min(1, "分片数量不合法"), rules.Max(constant.MaxChunkCount, "分片数量不合法")); err != nil {
		return err
	}
	return validate.Validate(r.Type, rules.Required("上传类型不合法"), rules.In("上传类型不合法", enum.UploadTypeLocal))
}
