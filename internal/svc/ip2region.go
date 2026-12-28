package svc

import (
	"github.com/lionsoul2014/ip2region/binding/golang/service"
	"github.com/mzjianlu/go-backstage-template/internal/common/constant"
	"github.com/mzjianlu/gokit/path/file"
	"github.com/mzjianlu/tangyuan/core/logz"
)

// IP2Region 进程内 IP 归属地查询。
type IP2Region struct {
	client *service.Ip2Region
}

// NewIP2Region 加载 etc/ip2region 下的 IPv4 与 IPv6 库。文件缺失或校验失败时终止启动。
func NewIP2Region() *IP2Region {
	v4Path, err := file.RunJoin("etc", constant.IP2RegionDir, constant.IP2RegionV4File)
	if err != nil {
		logz.Fatal("定位 IPv4 归属地库失败", logz.Err(err))
	}
	v6Path, err := file.RunJoin("etc", constant.IP2RegionDir, constant.IP2RegionV6File)
	if err != nil {
		logz.Fatal("定位 IPv6 归属地库失败", logz.Err(err))
	}

	client, err := service.NewIp2RegionWithPath(v4Path, v6Path)
	if err != nil {
		logz.Fatal("初始化 IP 归属地查询失败", logz.Err(err))
	}
	return &IP2Region{client: client}
}

// Search 按 IP 查询归属地。查不到或出错时返回空字符串。
func (r *IP2Region) Search(ip string) string {
	if r == nil || r.client == nil || ip == "" {
		return ""
	}
	region, err := r.client.Search(ip)
	if err != nil {
		logz.Error("查询登录地点失败", logz.String("ip", ip), logz.Err(err))
		return ""
	}
	return region
}

// Close 关闭归属地查询服务。
func (r *IP2Region) Close() {
	if r == nil || r.client == nil {
		return
	}
	r.client.Close()
}
