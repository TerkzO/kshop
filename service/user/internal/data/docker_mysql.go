package data

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/ory/dockertest/v3"
)

/*
参数:

	img: Docker镜像名(如"mariadb") version: 镜像标签(如"8.0","latest")

返回值:

	string：数据库连接字符串 (DSN)，可以直接复制到 gorm.Open 或 sql.Open 中使用。
	func()：清理回调函数。测试结束时调用它，用于停止并删除刚才创建的 Docker 容器，不留垃圾。
*/
func DockerMysql(img, version string) (string, func()) {
	return innerDockerMysql(img, version)
}

// 初始化Docker Mysql容器
func innerDockerMysql(img, version string) (string, func()) {
	pool, err := dockertest.NewPool("") // 自动识别本地的 Docker 环境
	pool.MaxWait = time.Minute * 2      // 设置等待容器启动的超时上限（防止 Docker 卡死导致测试永久挂起）。
	if err != nil {
		log.Fatalf("Could not connect to docker:%s", err)
	}

	/*
		启动Mysql容器:
			pool.Run：等同于执行 docker run -d -e MYSQL_ROOT_PASSWORD=1234 ...。
			MYSQL_ROOT_HOST=%：允许 root 用户从任意 IP 连接。如果不加这个，容器内的 root 只允许 localhost 登录，从宿主机映射端口连接会报错。
	*/
	resource, err := pool.Run(img, version, []string{"MYSQL_ROOT_PASSWORD=1234", "MYSQL_ROOT_HOST=%"})
	if err != nil {
		log.Fatalf("Could not start resource:%s", err)
	}

	constr := fmt.Sprintf("root:1234@(localhost:%s)/mysql?parseTime=true",
		resource.GetPort("3306/tcp")) // 动态端口映射：dockertest 会将容器的 3306 映射到宿主机的一个随机空闲端口（例如 32768）。这样做的好处是并发运行测试不会端口冲突。

	/*
		重试机制 —— 等待 MySQL 真正就绪
		pool.Retry 会不断调用传入的匿名函数，直到成功返回 nil 或超时。
		这里循环尝试 Ping()，确保了函数返回的连接字符串是立即可用的。
	*/
	if err := pool.Retry(func() error {
		var err error
		db, err := sql.Open("mysql", constr)
		if err != nil {
			return err
		}
		return db.Ping()
	}); err != nil {
		log.Fatalf("Could not connect to docker:%s", err)
	}

	// 回调函数关闭容器
	return constr, func() {
		// pool.Purge(resource)：
		// 	执行 docker rm -f <container_id>，强制删除容器。
		if err = pool.Purge(resource); err != nil {
			log.Fatalf("Could not purge resource:%s", err)
		}
	}
}
