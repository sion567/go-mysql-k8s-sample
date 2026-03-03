package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	_ "github.com/go-sql-driver/mysql"
)

// 匿名导入 (_)：告诉编译器：“我知道我没直接调用这个包里的函数，但我需要运行它的初始化逻辑，请不要删掉它” [Go MySQL Driver 官方使用指南]。

// User 定义数据结构
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

// 数据库连接信息
const (
	USERNAME = "go_app_user"
	PASSWORD = "AppSpecificPassword"
	NETWORK  = "tcp"
	SERVER   = "mysql"
	PORT     = 3306
	DATABASE = "testdb"
)

var db *sql.DB

// initDB 包含重试逻辑的数据库连接
func initDB() {
	// DSN 格式: 用户名:密码@tcp(mysql服务名:端口)/数据库名
	// 注意：这里的 mysql 是 K8s Service 的名称
	dsn := "go_app_user:AppSpecificPassword@tcp(mysql:3306)/testdb"
	// dsn := fmt.Sprintf("%s:%s@%s(%s:%d)/%s", USERNAME, PASSWORD, NETWORK, SERVER, PORT, DATABASE)

	var err error
	for i := 0; i < 10; i++ { // K8s 中 MySQL 启动较慢，重试10次
		db, err = sql.Open("mysql", dsn)
		if err == nil {
			err = db.Ping()
		}

		if err == nil {
			log.Println("成功连接到 MySQL 数据库")
			return
		}

		log.Printf("数据库连接失败 (第 %d 次重试): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}
	log.Fatal("无法连接到数据库，程序退出")
}

// 自动创建表并插入测试数据
func setupTable() {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INT AUTO_INCREMENT PRIMARY KEY,
		username VARCHAR(50) NOT NULL
	);`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("创建表失败:", err)
	}

	// 检查是否有数据，没数据就插一条
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO users (username) VALUES ('admin'), ('minikube-user')")
	}
}

func main() {
	// 1. 初始化数据库
	initDB()
	setupTable()

	// 2. 初始化 Gin
	r := gin.Default()

	// 初始化并绑定 Prometheus 中间件
	// p := ginprometheus.NewPrometheus("gin")
	// p.Use(r) // 这会自动创建并挂载 /metrics 接口

	// 3. 路由定义
	// GET /api/users - 获取用户列表
	r.GET("/api/users", func(c *gin.Context) {
		rows, err := db.Query("SELECT id, username FROM users")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "数据库查询出错"})
			return
		}
		defer rows.Close()

		var users []User
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Username); err != nil {
				continue
			}
			users = append(users, u)
		}

		c.JSON(http.StatusOK, users)
	})

	// POST /api/users - 添加一个用户
	r.POST("/api/users", func(c *gin.Context) {
		var newUser User
		if err := c.ShouldBindJSON(&newUser); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
			return
		}

		result, err := db.Exec("INSERT INTO users (username) VALUES (?)", newUser.Username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "写入数据库失败"})
			return
		}

		id, _ := result.LastInsertId()
		newUser.ID = int(id)
		c.JSON(http.StatusCreated, newUser)
	})

	// 基础存活检查：只要 Gin 跑着就返回 OK
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "alive"})
	})

	// 业务就绪检查：检查数据库连接是否正常
	r.GET("/readyz", func(c *gin.Context) {
		err := db.Ping()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready", "error": "db connection failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	// 4. 启动服务
	fmt.Println("🚀 服务正在启动，端口 :8080")
	r.Run(":8080")
}
