package data_test

import (
	"context"
	"testing"
	"user/internal/conf"
	"user/internal/data"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	// 测试运行器 (Test Runner)
	// 怎么组织测试流程？怎么控制生命周期？
	// Describe, BeforeSuite, It
	. "github.com/onsi/ginkgo"
	// 断言/匹配器库 (Matcher Library)
	// 怎么判断结果对不对？怎么写断言更好读？
	// Expect().To(), Expect().NotTo()
	. "github.com/onsi/gomega"
)

// 测试data方法 (当前目录go test测试)
func TestData(t *testing.T) {
	// 这是 Ginkgo 和 Gomega 的粘合剂。
	// 它告诉 Gomega（断言库）：当断言失败时，请调用 Ginkgo 的 Fail 函数来标记测试失败，而不是直接 panic。
	RegisterFailHandler(Fail)
	// 通知Ginkgo启动测试执行引擎。如果您的任何 specs 失败，Ginkgo 将自动使 testing.T 失败。
	// 它会扫描当前包下所有 var _ = Describe(...) 或 var _ = It(...) 定义的测试用例。
	RunSpecs(t, "test biz data")
}

var cleaner func()      // 定义删除mysql容器的回调函数
var Db *data.Data       // 用于测试的data, 所有测试用例 (It) 都会复用这个连接，避免了反复创建销毁容器的开销。
var ctx context.Context // 上下文

// initialize AutoMigrate gorm自动建表迁移
func initialize(db *gorm.DB) error {
	err := db.AutoMigrate(
		&data.User{},
	)
	return errors.WithStack(err)
}

// 生命周期管理
// ginkgo 使用BeforeEach为Specs设置状态
// 全局准备
var _ = BeforeSuite(func() {
	// 执行测试数据库操作之前, 连接之前docker容器创建的mysql
	con, f := data.DockerMysql("mariadb", "latest") // 启动 Docker 容器
	cleaner = f                                     // 测试完
	// 构建配置对象
	config := &conf.Data{
		Database: &conf.Data_Database{
			Driver: "mysql",
			Source: con,
		},
	}

	// 初始化 ORM 连接和仓储层实例
	db := data.NewDB(config)
	mySQLDb, _, err := data.NewData(config, nil, db, nil)
	if err != nil {
		return
	}
	Db = mySQLDb

	// 自动建表 (Migration)
	err = initialize(db)
	if err != nil {
		return
	}

	// Gomega 断言：确保上述步骤没有报错
	Expect(err).NotTo(HaveOccurred())
})

// 测试结束后,调用回调函数, 关闭并删除docker容器
// 全局清理(无论测试用例是成功还是失败，AfterSuite 一定会执行)
var _ = AfterSuite(func() {
	cleaner() // 执行 docker rm -f，防止测试容器堆积占满硬盘。
})
