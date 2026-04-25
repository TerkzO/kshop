package server

import (
	"user/internal/conf"

	consul "github.com/go-kratos/kratos/contrib/registry/consul/v2"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/google/wire"
	consulAPI "github.com/hashicorp/consul/api"
)

// ProviderSet is server providers.
var ProviderSet = wire.NewSet(NewGRPCServer, NewRegisterar)

// NewRegisterar 引入consul
func NewRegisterar(conf *conf.Registry) registry.Registrar {
	// 从配置中获取 Consul 的地址（如 127.0.0.1:8500）和协议（http 或 https），设置到客户端配置中。
	c := consulAPI.DefaultConfig()
	c.Address = conf.Consul.Address
	c.Scheme = conf.Consul.Scheme

	// 实例化一个与 Consul Agent 通信的客户端。
	cli, err := consulAPI.NewClient(c)
	if err != nil {
		panic(err)
	}

	// 调用 Kratos 的 consul 适配包，将 API 客户端包装成符合 Kratos registry.Registrar 接口的注册器。
	// consul.WithHealthCheck(false):
	// 	禁用了 Kratos 自动向 Consul 注册健康检查（TTL Check）的行为。
	r := consul.New(cli, consul.WithHealthCheck(false))
	return r
}
