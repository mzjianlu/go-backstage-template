package types

import (
	"fmt"
	"github.com/mzjianlu/gokit/serializable/json"
)

// UserExtra 用户其他信息。
type UserExtra struct {
	// Avatar 头像访问路径，可空。
	Avatar string `json:"avatar,omitempty"`
}

// Scan 从 JSON 列读入其他信息。空值得到零值。
func (e *UserExtra) Scan(src any) error {
	if e == nil {
		return fmt.Errorf("其他信息为空")
	}
	if src == nil {
		*e = UserExtra{}
		return nil
	}
	var raw []byte
	switch v := src.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("其他信息类型不支持")
	}
	if len(raw) == 0 {
		*e = UserExtra{}
		return nil
	}
	return json.Unmarshal(raw, e)
}
